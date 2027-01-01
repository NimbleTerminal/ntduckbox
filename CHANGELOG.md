# CHANGELOG

## v0.5.0 (2027-01-01)

 * Sign and notarize the macOS programs in the release archives, and record a signed build provenance attestation for every archive. A release stops if signing fails. The archives of v0.4.0 and earlier had neither, and are no longer published; their tags remain.
 * The CLI reports the version that Go records from the tag, so a binary from `go install` no longer says `dev`.
 * Require Go 1.27, up from 1.26.
 * Update MCP Go to `v1.10.0` and indirect Go dependencies. The engines stay at DuckDB 2.0.1 and Haybarn 2.0.1-rc3, the newest of each.

## v0.4.0 (2026-12-11)

 * Preserve the configured time zone and Gregorian calendar when the connection pool replaces a connection.
 * Include the full `docs/` tree in release archives, update `docs/haybarn.md` for Haybarn 2.0 platform targets, and record the DuckDB-Wasm and Haybarn-Wasm browser SQL boundary feasibility probe in `docs/wasm-boundary.md`.
 * Update the default DuckDB driver to `v2.20001.0`, MCP Go to `v1.7.0`, and indirect Go dependencies.
 * Pin the Haybarn engine to the 2.0 line (`v2.20001.0-rc.3`, built from DuckDB 2.0.1) so both builds run the same DuckDB major: database files now interoperate between the default and Haybarn builds, and the `enable_profiling()` / `enable_logging()` session-setting divergence present on the older Haybarn 1.5.x line is gone (both engines now reject them under `lock_configuration`). This is a deliberate pre-release pin for engine parity and should move to a stable `v2.20001.0` tag once published. The 2.0 line relocates the native library bindings to `haybarn-extensions.query.farm/go/libhaybarn/*`, drops prebuilt `darwin/amd64` static libraries (default DuckDB builds still support `darwin/amd64`), and targets `x86-64-v3` (AVX2) on `linux/amd64`.
 * Add `TestSandboxFunctionGates` and `TestCheckpointCannotWrite` regression tests pinning that additional file readers (`read_blob`, `read_json`, `read_json_auto`, `read_ndjson`, `parquet_metadata`, `parquet_schema`), external-resource table functions (`copy_database`, `create_external_resource`, `register_external_resource`, `add_parquet_key`), and session-setting mutators cannot reach the sandbox boundary, and that `checkpoint()` (a `STATEMENT_TYPE_SELECT` table function) cannot write to a read-only or in-memory database.

## v0.3.0 (2026-11-08)

 * Start `QueryTimeout` after acquiring the pooled connection so queued queries are not penalized by an earlier slow query's execution time, and strip the engine's multi-line `INTERRUPT Error` suffix from timed-out or canceled query errors.
 * Add `Options.TimeZone` (default `"UTC"`) and pin `Calendar = 'gregorian'` before locking configuration, and format top-level `TIMESTAMPTZ` / `TIMESTAMPTZ_NS` and `TIMESTAMP` / `TIMESTAMP_NS` columns in `JSONRows` and `JSONColumnar` as RFC 3339 / ISO 8601 strings inside DuckDB's `to_json` query.
 * Document the accepted and rejected SQL statement surface (`DESCRIBE`, `SUMMARIZE`, `SHOW TABLES`, `UNPIVOT`, and static `PIVOT ... ON col IN (...)`), and return explicit `ErrNotSelect` messages for `EXPLAIN` and dynamic `PIVOT` without `IN (...)`.
 * Add `SetAllViews` (`ViewSet{Parquet, CSV, SQL}`) to replace Parquet, CSV, and SQL views atomically in a single transaction, and enumerate every invalidated SQL view when a standalone `SetParquetViews` or `SetCSVViews` update breaks remaining SQL views.
 * Add `Validate(ctx, sql)` and sentinel errors `ErrNotSelect`, `ErrPermission`, and `ErrBinder` so hosts can validate queries or classify query rejections with `errors.Is` without maintaining a separate SQL regex allowlist.
 * Add structured catalog introspection: `Columns(ctx, names...)` returning `[]Column{Name, Type}` (`CSVColumn` is now an alias for `Column`) and `Views(ctx)` returning `[]ViewInfo{Name, Kind, Source}` (`ParquetViewKind`, `CSVViewKind`, `SQLViewKind`).
 * Add per-call `QueryOptions.MaxChars` (bounded by `Options.MaxChars`), size-based row truncation for `JSONRows` and `JSONColumnar` when `Truncate: true`, and `Result.Bytes` and `Result.Elapsed` metadata.
 * Add `Options.Attach` (`[]Attachment{Path, Alias}`) to attach existing `.duckdb` files read-only at `Open` before disabling external access and locking configuration, adding each attached catalog's `main` schema to `search_path` without allowlisting its parent directory, and document that DuckDB treats attached database files themselves as readable paths.
 * Add `SetCSVViews` (`map[string]CSVView`) to define and replace CSV-backed views in an in-memory database from paths and optional ordered `[]CSVColumn{Name, Type}` definitions, validating the CSV header in order through the locked engine before pinning column types.
 * Add `SetViews` (`map[string]string`) for host-defined SQL views in an in-memory database, wrapping each query body as a subquery, validating it with `Conn.Prepare` (`STATEMENT_TYPE_SELECT`), and creating views in dependency passes under the locked settings. `SetParquetViews`, `SetCSVViews`, and `SetViews` manage independent view sets so CSV views can be swapped at runtime without dropping dependent SQL views, while rejecting Parquet or CSV updates that invalidate remaining SQL views.
 * Document the host-views design, catalog mechanics, `VALUES`-backed metadata views, `TIMESTAMPTZ_NS` and `SELECT * REPLACE` patterns, and threat-model analysis in `docs/host-views.md`.

## v0.2.2 (2026-11-07)

 * Update mcp-go to v1.5.0 and indirect Go dependencies, including go-json v0.12.0, cpuid v2.4.2, and golang.org/x/exp.

## v0.2.1 (2026-10-28)

 * Update mcp-go to v1.4.0 and indirect Go dependencies, including Arrow v18.8.0, go-json v0.11.2, and compress v1.20.3.
 * Reject `MaxRows` above `math.MaxInt-1` during Open to prevent row-limit overflow in all four formats.

## v0.2.0 (2026-10-25)

Breaking: the module path changed from the v0.1.0 name to `nimbleterminal.dev/ntduckbox`; update imports and `go.mod`.

 * Add `QueryWith` with `QueryOptions` for a per-call format, a per-call `MaxRows` capped by the host limit, and opt-in `Truncate`, returning a `Result` with the row count and a `Truncated` flag. Queries now fetch at most one row past the cap from the engine.
 * Add `JSONRows` and `JSONColumnar` formats, serialized by DuckDB's `to_json` so numbers, booleans, and nulls keep native JSON types. Available through `Options.Format`, `QueryFormat`, the MCP `format` argument, and the CLI `-format` flag; `Formats` lists every format.
 * Add `SetParquetViews` so hosts can define and replace Parquet-backed views in an in-memory database at runtime from names and paths, with no host SQL, no second driver connection, and no reopen. Paths outside `AllowedDirs` fail the call and leave the previous views in place; file-backed databases reject it.
 * Include linked documentation in both engine release archives, preserving the `docs/` layout for offline reading.
 * Rename the project to ntduckbox. The module path is now `nimbleterminal.dev/ntduckbox`, the command is `ntduckbox`, and the repository is `NimbleTerminal/ntduckbox`.
 * Lockdown tests now assert the engine's Permission and locked-configuration error types instead of any error, so a mistyped payload cannot pass as a denial.
 * Test the file allowlist against `read_text`, `glob`, `sniff_csv`, `query()`, quoted and identifier file sources, quoted function names, sibling-directory prefixes, traversal, symlinks, and HTTP/S3 paths, through the public API and directly against the engine.
 * Document that the engine allows writes inside an allowed directory, blocked only by the statement check, and recommend running the host in a container or on a locked-down filesystem.

## v0.1.0 (2026-10-23)

 * Add the `haybarn` build tag to link Haybarn, an independent derived distribution of DuckDB, through `haybarn-go`; expose `Engine`; package `_haybarn` CLI archives and test both engines in CI.
 * Add SECURITY.md with the disclosure policy, supported versions, and the scope of the sandbox boundary.
 * Cast query values to VARCHAR in DuckDB so dates, timestamps, intervals, lists, structs, and blobs use its text rendering instead of Go formatting.
 * Ignore repeated trailing semicolons and whitespace after a query.
 * Pin GitHub Actions to commit SHAs, upload CI fuzz failures as artifacts, check committed files for whitespace errors, and add a FUZZ_TIMEOUT override.
 * Add SQL-isolation and CSV/Markdown property fuzzing, a Task runner, and CI fuzz smoke tests.
 * Preserve single-column empty strings in CSV output instead of emitting blank lines that readers skip.
 * Add locked-down file-backed and in-memory DuckDB queries with explicit local directory access, immutable configuration, and read-only transactions.
 * Add query, list_tables, list_views, and describe MCP tools, bounded CSV/Markdown output, and a STDIO server.
 * Test engine lockdown, query restrictions, filesystem access, output limits, MCP errors, and cancellation recovery.
 * Add Task-based validation, Linux/macOS CI on Go 1.26 and stable, tagged CLI releases with checksums, and weekly dependency updates.
