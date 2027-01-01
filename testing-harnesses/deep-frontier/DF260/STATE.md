# DF260 state

- Status: **ACTIVE**. Contributor slot 1 of DF260-DF263 (DF261 adjacency, DF262 traversals, DF263 integrator and publisher).
- Owner token: df260-. Lease claimed 2027-01-01T23:03:36Z, renewed 2027-01-01T23:41:50Z, expires 2027-01-02T02:41:50Z.
- Baseline pin: research/next 9f0f38aced86379b42679a17ed013d0561de3b79 (DF256_COMPLETE DF257_COMPLETE DF258_COMPLETE DF259_COMPLETE DF256_DF257_DF258_DF259_INTEGRATED,
  all leases released), engine blob d73fae9053e9de0fa35dbe0f09625b228c1411e1. Gates there (DF259 raw/gate.txt): fast 245 s and authority 1312 s, both PASS on 9f60d09c.
- Predecessor slot DF256: DF256_READY, released, integrated and published. No recovery needed.

## Scope
Selected: a graph is one record collection (section 16zz22, `zeros3 graph`): schema, vertices, edges by source, ways in, places, keys in one map under one root, guarded by the root's note and the feature `recordsgraph`.
Compared in the lab (zeros3_df260_lab_test.go, tag df260lab): edges by ID with two lists of keys; two typed collections and three indexes in one transaction; a record of each vertex with its edges.
Done: engine, tests, independent decoder (code/zgr.py), NetworkX oracle (code/oracle.py), planted defects. Running: lab, race, receipts. Then report and DF260_READY.
