# DF261 state

- Status: **ACTIVE**. Contributor slot 2 of DF260-DF263; DF263 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df261-f1d3901e583f. Lease claimed 2027-01-01T23:04:44Z, expires 2027-01-02T02:04:44Z.
- Baseline pin: research/next 9f0f38aced86379b42679a17ed013d0561de3b79 (DF256_COMPLETE DF257_COMPLETE DF258_COMPLETE DF259_COMPLETE
  DF256_DF257_DF258_DF259_INTEGRATED at 828e73ff, all leases released), engine blob d73fae9053e9de0fa35dbe0f09625b228c1411e1.
  Gates there (DF259 raw/gate.txt): fast first FAIL (fixture of TestDF229Interrupted), repaired; fast PASS 245 s, authority PASS 1312 s in full on 9f60d09c.
- Predecessor slot DF257: DF257_READY ed30ea26, released, integrated in the pin. No recovery needed.

## Selected scope (section 16zz23; 16zz22, 16zz24, 16zz25 are left to DF260, DF262, DF263)
- Adjacency indexes of edge collections, out and in, bound to one generation: self-contained pages of gap-coded lists (16zz23, `records adjacency`), names as numbers, runs of edits, folds that resume, bridges to other generations.
- Built and tested: section, HTTP, command, transactions (`Indexes`), zeros3_df261_test.go, lab (tag df261lab), code/judge.py (NetworkX).
- Left: adapter for DF260's graphs, planted defects, race, fuzz, retire-all, report, READY.
