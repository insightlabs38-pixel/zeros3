# DF271 state

- Status: ACTIVE. Integrator, publisher and sole final qualifier of DF268-DF271.
- Owner token: df271-70279e33b71d. Lease claimed 2027-01-02T11:59:53Z, expires 2027-01-02T15:59:53Z.
- Baseline pin: research/next cd62e7e792a79ee058d6b00142d87c5ba508c3fa (DF264_COMPLETE DF265_COMPLETE DF266_COMPLETE DF267_COMPLETE DF264_DF265_DF266_DF267_INTEGRATED, all leases released),
  engine blob 08ae5dfe8dfbe46c8d827c5d97676c5ae8282722. Gates there (DF267 raw/gate.txt): fast PASS 217 s and authority PASS 1149 s on d4848e63, after two repairs of old fixtures.
- Predecessor slot DF267: complete, released; no recovery needed. Launched 2027-01-02 (America/New_York), within EX-2026-12-22-01.

## Selected scope (section 16zz33; 16zz30-16zz32 are left to DF268-DF270)
1. Documents in 16zz21's SQL by the standard's SQL/JSON: paths (lax, strict, filters), JSON_EXISTS, JSON_VALUE, JSON_QUERY, and JSON_TABLE as a lateral source with nested paths; so joins, groups and cuts are those that are there.
2. What a condition on an unnested column says of the document goes to the source (an index of DF269, if one answers); every document is judged again.
3. Load and dump of NDJSON and JSON arrays: one generation or nothing, documents byte for byte, a digest as proof.
Baseline: the pin (opaque JSON records with declared fields; no arrays). Invariant: conditions in one filter hold for one element; rows are those that the standard says, in number, too. Independent: PostgreSQL 18.6, DuckDB.

## Progress
- Section 16zz33 is in zeros3.go: paths, functions, JSON_TABLE, IS JSON, `records load|dump`, `POST publish`. 21 queries over OSV and GH Archive equal PostgreSQL 18.6's answers (code/queries.sql, golden.py, judge.py).
- Next: random queries against PostgreSQL, regression tests in both modes, fuzz, race, defects, lab; then DF268-DF270 when READY.
