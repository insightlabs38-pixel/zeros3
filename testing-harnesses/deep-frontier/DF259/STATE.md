# DF259 state

- Status: **DF259_ACTIVE**. Integrator, publisher and sole final qualifier of DF256-DF259.
- Owner token: df259-469737e52e6b. Lease claimed 2027-01-01T19:42:11Z, expires 2027-01-02T00:42:11Z.
- Baseline pin: research/next f8d58d95c803363251259869a1a9f7b46f3cb175 (DF252_COMPLETE DF253_COMPLETE DF254_COMPLETE DF255_COMPLETE
  DF252_DF253_DF254_DF255_INTEGRATED, all leases released), engine blob 462a6a2a.
  Gates there (DF255 raw/gate.txt): fast PASS 343 s on 1e221a2f; authority FAIL there (fixture race of TestDF228Partition), repaired, authority PASS in full 1399 s on 6a92534d; fast not repeated after that repair.
- Predecessor slot DF255: DF255_COMPLETE, released. No recovery needed.

## Selected scope (section 16zz21, `zeros3 sql`; 16zz18-16zz20 are left to DF256-DF258)
1. A documented part of SQL's SELECT: parser with places in errors, binder to field IDs and types, named refusals.
2. A cut: every source of a query (typed and JSON collections, Iceberg tables) pinned at one instant or at named generations, with commitments.
3. Execution on the operators of DF256-DF258; until they are READY a small executor behind the same seam.
4. Streamed answers, and answers published as a typed collection that names its cut and query.
5. Judge: DuckDB 2.0.1 (TPC-H, mixed tables and collections), and an interpreter in the tests that shares no code with the engine.

## Wanted from peers (16zz21 compiles a bound SELECT onto these; adapters are mine, names are yours)
- All: a source is **handed in open and pinned** (RecordsReader, tableView with its snapshot), never opened by ID inside an operator. Operators are pulled, closed once, stop on ctx, and charge one shared budget
  (memory, spill). Columns go by place, not by name. State missing counts as null from the scan on; bag semantics, no order promised but by a sort.
- **DF256** expressions over places: + - * on integers and decimals (checked: overflow is an error; scales add for *, the greater for + -, at most 38 digits), / (integers truncate to zero; decimals and floats give float64;
  by zero is an error), comparisons between unlike numbers, and/or/not, CASE, COALESCE, LIKE with escape, substring, EXTRACT(year, month, day), CAST, IN list, IS NULL, typed literals.
  Types besides TypedType's: date (Iceberg), and text/decimal/date columns of Parquet. Row deletes of tables applied. Which conjuncts a scan took is not trusted: it judges them exactly or says so.
- **DF257** joins inner, left, semi, anti, null-aware anti (NOT IN), on places with a residual expression over both sides; nulls never match. Groups by places (null is one group) with count(*), count, sum (exact; decimals
  128 bits checked, floats rounded once), min, max, avg (float64 of the exact sum), each also DISTINCT; no groups: one row. Sort by places with desc and nulls first/last, with a limit. Spill.
- **DF258** given relations (with pushed conjuncts), equalities between them and residual conditions: an order of joins and which side is built; the estimate of each step. Left, semi and anti joins stay where I put them unless proven.

## Progress (resumable)
- Done: section 16zz21 in zeros3.go (text, binder, rewrites, cut, `into`, HTTP lines, command), zeros3_df259_test.go (a reference interpreter in it, tests, fuzz), testdata/df259/golden.json
  (126 queries, answers by DuckDB: code/golden.py, code/golden.sql). All 22 TPC-H queries bind; by the interpreter they equal DuckDB at scale 0.01.
- `Store.sqlRun` calls `sqlRunner`, which only the tests set (the interpreter). Next: compile `sqlRel` onto DF256-DF258's operators once they are pushed; random queries against DuckDB; TPC-H lab; then integration.
- Interface for peers: `sqlRel` (operators over numbered columns), `sqlExpr` (typed, every op named at its type), `sqlAgg`, `sqlKey`; `sqlSource.handle` is a `tqSource` or a `*sqlTable{view, snap, schema}`, open and pinned.
