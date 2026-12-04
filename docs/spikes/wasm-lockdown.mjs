// Diagnostic for a trusted test page. Every SQL statement is a test constant.
// Supply the engine's browser module, a selected bundle, and a loopback origin
// serving sample.parquet (one row, n=42) and signed Parquet extensions at /ext.
export async function probeLockdown(engine, bundle, origin = location.origin) {
    const fixture = new URL('/sample.parquet', origin);
    if (fixture.hostname !== '127.0.0.1' || fixture.origin !== location.origin) {
        throw new Error('Serve the test page and fixture on 127.0.0.1');
    }
    const worker = new Worker(bundle.mainWorker);
    const db = new engine.AsyncDuckDB(new engine.VoidLogger(), worker);
    const results = [];
    async function observe(label, operation) {
        try {
            results.push({ label, value: String(await operation()) });
        } catch (error) {
            results.push({ label, error: error.message });
        }
    }
    try {
        await db.instantiate(bundle.mainModule);
        await db.open({ allowUnsignedExtensions: false, opfs: { fileHandling: 'manual' } });
        const conn = await db.connect();
        const query = (label, sql) => observe(label, () => conn.query(sql));
        await query('engine version', 'SELECT version()');
        await observe('prepare two SELECTs', async () => {
            const stmt = await conn.prepare('SELECT 1; SELECT 2');
            await stmt.close();
            return 'accepted';
        });
        await conn.query("SET custom_extension_repository='" + fixture.origin + "/ext'");
        await conn.query('LOAD parquet');
        const response = await fetch(fixture);
        if (!response.ok) throw new Error('Missing sample.parquet');
        await db.registerFileBuffer('buffer.parquet', new Uint8Array(await response.arrayBuffer()));
        await db.registerFileURL('remote.parquet', fixture.href, engine.DuckDBDataProtocol.HTTP, false);
        const bufferSQL = "SELECT n FROM read_parquet('buffer.parquet')";
        const urlSQL = "SELECT n FROM read_parquet('remote.parquet')";
        // Positive controls must succeed before a later denial has meaning.
        for (const sql of [bufferSQL, urlSQL]) {
            const table = await conn.query(sql);
            if (table.numRows !== 1 || Number(table.getChild('n').get(0)) !== 42) {
                throw new Error('Expected one fixture row with n=42');
            }
        }
        await conn.query('CREATE TABLE ticks AS ' + bufferSQL);

        // Continue on individual setting errors to measure compatibility.
        // A production constructor must discard the instance on its first error.
        for (const setting of [
            'autoload_known_extensions=false', 'autoinstall_known_extensions=false',
            'allow_community_extensions=false', 'allow_unsigned_extensions=false',
            'allowed_directories=[]', 'allowed_paths=[]', 'allowed_configs=[]',
            "disabled_filesystems='HTTPFileSystem,S3FileSystem'",
            'enable_external_access=false', 'lock_configuration=true',
        ]) {
            await query(setting, 'SET ' + setting);
        }
        const sibling = await db.connect();
        try {
            await observe('configuration seen by second connection', () =>
                sibling.query("SELECT current_setting('lock_configuration') AS locked"));
        } finally {
            await sibling.close();
        }
        await conn.query('BEGIN TRANSACTION READ ONLY');
        try {
            await query('materialized table', 'SELECT n FROM ticks');
            await query('registered buffer after lock', bufferSQL);
            await query('registered URL after lock', urlSQL);
        } finally {
            await conn.query('ROLLBACK');
        }
        await conn.close();
        return results;
    } finally {
        try { await db.terminate(); } finally { worker.terminate(); }
    }
}
