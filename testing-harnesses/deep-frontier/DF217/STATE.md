# DF217 state

- Status: **DF217_READY**. Contributor slot 2 of group DF216-DF219; DF219 integrates, qualifies and publishes. Report: README.md.
- Owner token: df217-c058b44e3cd0. Lease RELEASED 2026-12-27T01:45:42Z; renewal stopped.
- Baseline pin: research/next 3d9d7c5f30e5a73841e6654bff88e65ea6563f64 (DF212_COMPLETE DF213_COMPLETE DF214_COMPLETE DF215_COMPLETE
  DF212_DF213_DF214_DF215_INTEGRATED, all leases released), engine blob 57fb5ab3bb14a7bbd6c84ac480afda30296e8156; both gates clean there (DF215 raw/gate.txt).
- Predecessor slot DF213: COMPLETE, READY and released, published at the pin. No recovery was needed.
- Candidate: commit 50e2652a5ac3917c37b111a72f6f865ce24547db; zeros3.go 45f98aa3b8cebcf5e956b6c661b0ea8b92ddc74e,
  zeros3_df217_test.go e0a4afba74baa6961e128eb5f09e079d7ed012bb, zeros3_df217_lab_test.go e1d1b283665a2278175573f1290a64eca2fb8bbe (build tag df217lab).
  The commit after it holds only this file.
- Held-out rounds (raw/held.jsonl) ran on engine 86abda5828b30c553214336e792ff321277b4478; the candidate differs only in letting
  `array define -new` create an offline store. Focused tests: raw/tests.txt (race and fuzz on 26c86288, the selection again on the candidate).
- Also changed: srcmap.py (one row), docs OPERATIONS, ARCHITECTURE, ZEROS3_PROTOCOL, STATUS; testdata/df217. Development file zeros3_array.go
  of the earlier active checkpoints is gone; its content is section 16zz3.
- Not run, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Not regenerated: source map, producer sums
  (TestDF45ProducerIdentity fails until then), test costs (timings in raw/tests.txt).
- Held-out expectation missed, reported: 4 for ERA5 (bytes of levels again after a sparse edit, 0.73 for a bound of 0.6).
- Interfaces and allocations: README.md, "For DF219". Remaining obligations: none.
