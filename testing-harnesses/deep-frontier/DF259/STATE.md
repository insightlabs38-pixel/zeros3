# DF259 state

- Status: **DF259_COMPLETE**. DF256_COMPLETE DF257_COMPLETE DF258_COMPLETE DF259_COMPLETE DF256_DF257_DF258_DF259_INTEGRATED. Integrator, publisher and sole final qualifier of DF256-DF259.
- Owner token: df259-469737e52e6b. Lease claimed 2027-01-01T19:42:11Z, RELEASED 2027-01-01T22:44:14Z with this commit; no renewal follows.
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

## Progress (resumable)
- Own feature done: section 16zz21, zeros3_df259_test.go, testdata/df259, lab (tag df259lab), code/, raw/. Report: README.md.
- Integrated, all READY, released, on the same pin, identities checked: DF256 cb7e8ac4, DF257 ed30ea26, DF258 d84ad576 (merge commits; code/merge.py merges section by section). Trial merges of earlier heads are in the history.
- Done on the combined tree: the group's tests and DF213, DF242, DF244-DF247 in both modes (120 pass in each), source map, producer sums, TPC-H, random queries.
- Race, defects, costs of the 54 new tests: done (raw/). Candidate frozen with this commit: zeros3.go blob d73fae9053e9de0fa35dbe0f09625b228c1411e1.
- Gates: fast FAIL on 14ff6f92 (a fixture as old as the pin), repaired; fast and authority PASS in full on 9f60d09c. raw/gate.txt.
- Published to research/next by a fast-forward from f8d58d95. Nothing is pending. The next group is not started here.
