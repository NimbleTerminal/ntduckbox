# DuckDB-Wasm boundary feasibility, 2026-12-03

**Recommendation. Keep browser SQL host-authored for now.** A chart can bind
user-supplied values to a fixed query today. Exposing arbitrary SQL under
`ntduckbox.Open` would require engine and driver capabilities the current Wasm
packages do not expose. The feasibility probe uses trusted, fixed statements.
It is not a browser implementation of the gate.

## What ran in Chrome

| Observation | DuckDB-Wasm 1.32.0 | Haybarn-Wasm 2.0.1-rc3 |
| --- | --- | --- |
| SQL `version()` | v1.4.3 | v2.0.1 |
| Preparing two literal SELECT statements together | Rejected | Rejected |
| Native setting `allowed_configs=[]` | Unknown setting | Accepted |
| A second connection reports `lock_configuration` | true | true |
| Read registered Parquet buffer and URL before locking | Both returned 42 | Both returned 42 |
| Same reads after disabling external access and locking | Both permission errors | Both permission errors |
| Read the materialized row inside `BEGIN TRANSACTION READ ONLY` | 42 | 42 |

The probe loaded each engine's signed Parquet extension during trusted setup
and used a synthetic one-row fixture. All fixture and extension requests went
to loopback. It continued after a setting error to measure subsequent behavior.
Production setup must destroy the instance on any required setting failure.

## Six design findings

1. **Statement validation and errors.** Both worker APIs reject the two-statement
   prepare. Their public prepared-statement interfaces return a handle, with
   no native statement type or extracted statement count. Tokenization alone
   cannot establish the single-SELECT contract. Engine permission and catalog
   failures arrived as JS errors with text. The Go bridge retains the message.
   A browser driver needs a side-effect-free, engine-backed single-statement
   prepare with a statement kind and structured engine error codes, including
   binder, catalog, parser, permission and interrupt. Executing the validated
   statement must preserve that decision. SQL prefix checks and parsing error
   messages cannot supply those guarantees.
2. **Creation and lockdown.** The bridge calls `instance.open({})`; a DSN's
   `access_mode` applies to the subsequent attachment. Both engines expose
   creation options including `accessMode`, `allowUnsignedExtensions` and
   manual OPFS registration. A dedicated constructor must own those options
   and the trusted initialization sequence. Load approved data first, disable
   automatic installation/loading, close filesystem access, then lock settings
   before handing out a query handle. The default stable browser engine
   rejects a setting required by native Open. The probe exercised the settings
   in its source; it did not establish parity for the entire native initializer.
3. **Instance ownership.** A second connection saw the first connection's lock.
   The current singleton also shares its catalog and registered files. Create
   a separate worker and `AsyncDuckDB` instance for each box. Give its owner a
   private connector with deterministic close/termination, including on failed
   initialization. Opening another connection on the singleton provides no
   instance isolation.
4. **Host data.** Registration makes a file known to the Wasm runtime. It
   did not grant continued read access after lockdown. Materializing a table
   during setup worked with both pins. Prefer an explicit collection of
   host-provided buffers and named tables in place of `AllowedDirs`. Fetch
   approved URLs in trusted host code first. Browser `Options.Attach` would
   need explicit registered database bytes, read-only attachment and separate
   tests covering the entire attached file. That attachment path is unverified.
5. **Threat model.** The proposed gate would accept SQL from an untrusted
   caller in a trusted page. Give the worker a narrow query interface and
   keep registration, configuration and the raw bridge private. Hostile
   same-origin JavaScript can still access page data and use its own network
   APIs. Enforce CSP `connect-src` on the page and the worker, restrict script
   and worker sources, and serve approved assets locally for offline use.
   CSP is the stronger independent network perimeter; any allowed destination
   still matters. Output limits also leave intermediate Wasm allocations and
   worker CPU time unbounded.
6. **TinyGo.** In a scratch module, TinyGo 0.44.0 with `-target wasm -gc=boehm`
   compiled the current query and formatting code with a compile-only adapter
   that always fails to open. Including the MCP file failed with Go 1.27.4 on
   runtime map symbols; with Go 1.26.9 it failed in mcp-go on missing
   `http.Server.ListenAndServeTLS`. A future browser target should exclude MCP
   and the native CGO drivers. This was a compile check, not execution of the
   native API through a Wasm adapter.

In addition to statement metadata, typed errors and a private engine
constructor, ntshim would need cancellation or worker termination on deadline
and a connection lifecycle that supports read-only transactions, rollback and
discard after errors. The engines accepted read-only transaction SQL; the
current Go driver rejects `Begin` and ignores query contexts. No browser gate
was shipped. The native suite's full statement, URL, extension, file and
write-denial matrix remains an acceptance requirement.

## Repeating the probe

Use a trusted loopback test page with the engine's browser module and matching
worker/Wasm bundle. Serve the worker from the same origin. Create
`sample.parquet` with DuckDB's
`COPY (SELECT 42 AS n) TO 'sample.parquet' (FORMAT PARQUET)`. Mirror the
engine's signed `parquet.duckdb_extension.wasm` under
`/ext/v1.4.3/wasm_eh/` or `/ext/v2.0.1/wasm_eh/`, respectively. Serve on
`127.0.0.1`. Import the saved probe and pass the upstream module and the
result of its `selectBundle` call. It terminates its private worker on exit.

```js
import { probeLockdown } from './spikes/wasm-lockdown.mjs';
console.table(await probeLockdown(engine, bundle));
```

The corresponding ntshim browser regression is `TestBrowserIntegerParams`.
Go 1.27.4 and TinyGo 0.44.0 passed it on both engines. Direct JS BigInt binding
raised a JSON serialization TypeError in both workers. Decimal binding
preserved 1795109400000000001 in a bare VARCHAR, a BIGINT cast, a comparison
against adjacent BIGINT rows and the Arrow API.
