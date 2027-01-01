# DF262 state

- Status: **DF262_ACTIVE**. Contributor slot 3 of DF260-DF263; DF263 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df262-cc961e478fed. Lease claimed 2027-01-01T23:03:39Z, renewed, expires 2027-01-02T02:55:04Z.
- Baseline pin: research/next 9f0f38aced86379b42679a17ed013d0561de3b79 (DF256_COMPLETE DF257_COMPLETE DF258_COMPLETE DF259_COMPLETE
  DF256_DF257_DF258_DF259_INTEGRATED, all leases released), engine blob d73fae9053e9de0fa35dbe0f09625b228c1411e1.
  Gates there (DF259 raw/gate.txt): fast PASS 245 s, authority PASS 1312 s in full on 9f60d09c, after a first fast run that failed one test (TestDF229Interrupted, repaired there).
- Predecessor slot DF258: DF258_READY d84ad576, released, integrated in the pin. No recovery needed.

## Selected scope (section 16zz24, `zeros3 traverse`, POST records/traverse; 16zz22, 16zz23, 16zz25 are left to DF260, DF261, DF263)
- reach, path (by edges or by cost, one or all), walks of patterns; exact witnesses; one or both ends; budgets; relational operators (TraverseReach, TraverseExpand).
- Seam TraverseSource, with an own adapter over typed collections (keys, index), other relations in memory.

## Progress (resumable)
- Engine, tests, goldens (testdata/df262, code/golden.py), lab (tag df262lab, code/prep.py, judge.py), 45 of 45 planted defects (code/defects.py): done.
- Next: lanes on the full test build, roads in the lab, report, READY.
