# DF208 state

- Status: **DF208_READY**. Contributor slot 1 of group DF208-DF211; DF211 integrates, qualifies and publishes. Report: README.md.
- Owner token: df208-ff76de1a9ec3. Lease RELEASED 2026-12-26T14:28:43Z; renewal stopped.
- Baseline pin: research/next 55807f47aa3369f86c3105ad7f4abd0c76bc0883 (DF204_COMPLETE DF205_COMPLETE DF206_COMPLETE DF207_COMPLETE
  DF204_DF205_DF206_DF207_INTEGRATED, all leases released), engine blob 367e0d4cf7129644c1a54e30b5a637db4be4da66. Both gates clean there (DF207 raw/gate.txt).
- Predecessor slot DF204: READY d097cffe, released, integrated in the pin. No recovery needed.
- Candidate: commit 95212f275b276fc87621f0b9cef38d56d29514a2; zeros3.go 30915b4b3bf8da275207ae68fe384fb0034aa388, zeros3_df208_test.go 3006a6a5b01e1429bda263e15771144ed038ec64. The commit after it changes this file only.
- Also changed: testing-harnesses/z4/c1/srcmap.py (one row), docs PROTOCOL, ARCHITECTURE, OPERATIONS, STATUS. No test of others changed.
- **Taken:** section 16za2, file tree root version 4, store feature `treemerge`, `tree_api` 2, routes `tree/diff` and `tree/merge`, field `merge` of a transaction's root.
- Not run, by assignment: scripts/validate.sh fast and authority. Not regenerated: producer sums (three TestDF45 tests fail until then), test costs (seconds in raw/tests.txt).
- Interfaces: README.md, "For DF211". Remaining obligations: none.
