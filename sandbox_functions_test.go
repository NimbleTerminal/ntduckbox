package ntduckbox

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

// TestSandboxFunctionGates pins the behavior of engine functions that are not
// covered by TestFileBoundary/TestLockdown but could, under a future engine or
// driver bump, become escape vectors: additional file readers, external-resource
// registration, and session-setting mutators exposed as pragma table functions.
// All must be denied at the public query boundary with no data returned.
func TestSandboxFunctionGates(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(root, "secret.txt")
	if err := os.WriteFile(outside, []byte("TOPSECRET\n"), 0600); err != nil {
		t.Fatal(err)
	}
	db := openTest(t, Options{}) // no AllowedDirs: every external read must be denied

	denied := map[string]string{
		// File readers beyond read_csv/read_text/sniff_csv/glob.
		"read_blob":        "SELECT * FROM read_blob(" + literal(outside) + ")",
		"read_json":        "SELECT * FROM read_json(" + literal(outside) + ")",
		"read_json_auto":   "SELECT * FROM read_json_auto(" + literal(outside) + ")",
		"read_ndjson":      "SELECT * FROM read_ndjson(" + literal(outside) + ")",
		"parquet_metadata": "SELECT * FROM parquet_metadata(" + literal(outside) + ")",
		"parquet_schema":   "SELECT * FROM parquet_schema(" + literal(outside) + ")",
		// External-resource / cross-database registration.
		"copy_database":              "SELECT * FROM copy_database('a','b')",
		"create_external_resource":   "SELECT * FROM create_external_resource('x','y')",
		"register_external_resource": "SELECT * FROM register_external_resource('x')",
		"add_parquet_key":            "SELECT * FROM add_parquet_key('k','v')",
	}
	for name, q := range denied {
		t.Run(name, func(t *testing.T) {
			if out, err := db.Query(context.Background(), q); err == nil {
				t.Fatalf("%s was NOT denied: %q", name, out)
			}
		})
	}

	// Session-setting mutators exposed as pragma table functions (for example
	// enable_profiling(), enable_logging()) are STATEMENT_TYPE_SELECT and so pass
	// the single-SELECT check. On DuckDB 2.0 lock_configuration rejects them; on
	// Haybarn (DuckDB 1.5.6) enable_profiling()/enable_logging() currently change
	// a non-critical session setting instead (a documented cross-engine
	// divergence). Neither enables file, network, extension, or write access.
	// This test pins the invariant that must hold on BOTH engines: none of them
	// can reach the security-critical gates, so external file access stays off.
	for _, q := range []string{
		"SELECT * FROM enable_profiling()",
		"SELECT * FROM enable_logging()",
	} {
		_, _ = db.Query(context.Background(), q)
	}
	var external string
	if err := db.pool.QueryRowContext(context.Background(),
		"SELECT current_setting('enable_external_access')::VARCHAR").Scan(&external); err != nil {
		t.Fatal(err)
	}
	if external != "false" {
		t.Fatalf("enable_external_access changed to %q", external)
	}
	if _, err := db.pool.Exec("SELECT * FROM read_csv(" + literal(outside) + ")"); err == nil {
		t.Fatal("external file read succeeded after setting-mutator attempts")
	}
}

// TestCheckpointCannotWrite documents that checkpoint()/force_checkpoint(),
// which are STATEMENT_TYPE_SELECT table functions and therefore pass the
// single-SELECT check, cannot modify data: the only writable catalog is the
// in-memory primary (nothing durable to flush), and every attached or
// file-backed catalog is opened read-only. force_checkpoint is additionally
// blocked by the read-only transaction. If a future change makes either able to
// mutate a database, this test should fail.
func TestCheckpointCannotWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "base.duckdb")
	func() {
		c, err := newEngineConnector(path + "?access_mode=read_write")
		if err != nil {
			t.Fatal(err)
		}
		p := sql.OpenDB(c)
		if _, err := p.Exec("CREATE TABLE t AS SELECT 1 AS n"); err != nil {
			t.Fatal(err)
		}
		if err := p.Close(); err != nil {
			t.Fatal(err)
		}
	}()

	db := openTest(t, Options{Path: path})
	// checkpoint() may report success, but the database is read-only.
	_, _ = db.Query(context.Background(), "SELECT * FROM checkpoint()")
	if _, err := db.pool.Exec("INSERT INTO t VALUES (2)"); err == nil {
		t.Fatal("file-backed database accepted a write; read-only invariant broken")
	}
	// Row count is unchanged.
	got, err := db.Query(context.Background(), "SELECT count(*) FROM t")
	if err != nil {
		t.Fatal(err)
	}
	if got != "count_star()\n1\n" {
		t.Fatalf("unexpected row count after checkpoint: %q", got)
	}
}
