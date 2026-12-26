# DF212 state

- Status: **DF212_READY**. Contributor slot 1 of group DF212-DF215; DF215 integrates, qualifies and publishes. Report: README.md.
- Owner token: df212-1511734dd888. Lease RELEASED 2026-12-26T20:05:36Z; renewal stopped.
- Baseline pin: research/next b1a0a2941f4ba044a4c4be6a3da3548758357cfb (DF208_COMPLETE DF209_COMPLETE DF210_COMPLETE DF211_COMPLETE
  DF208_DF209_DF210_DF211_INTEGRATED, all leases released), engine blob 13e90f420eedb4c0e3563f9919cbaf2fcf467ae9. Both gates clean there (DF211 raw/gate.txt).
- Predecessor slot DF208: READY cbce02d6, released, integrated in the pin. No recovery needed.
- Candidate: commit 5c760b3d7209c2a998ede2d878d07b373d80fb80; zeros3.go 8027cfc7353e9655963847323d1efe7f480302bb, zeros3_df212_test.go 0f350a9978f01be91c3afcaf0c34f5a74ef6b04c. The commit after it changes this file only.
- Also changed: testing-harnesses/z4/c1/srcmap.py (one row), STDLIB.md, STATUS.md, docs PROTOCOL, ARCHITECTURE, OPERATIONS; new testdata/df212. No test of others changed.
- **Taken:** section 16zz2, routes /_zeros3/v1/table/ and /_zeros3/v1/iceberg/, discovery `tables` 1, command `table`, field `table` of a transaction's root. No store feature, root version or journal record.
- Not run, by assignment: scripts/validate.sh fast and authority. Not regenerated: rgProducerSource (three TestDF45 tests fail until then), deps-proof.txt, test costs (seconds in raw/tests.txt).
- Interfaces: README.md, "For DF215". Remaining obligations: none.
