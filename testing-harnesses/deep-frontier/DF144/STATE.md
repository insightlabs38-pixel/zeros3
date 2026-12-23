# DF144 state

- Status: DF144_READY. Contributor slot 1 of group DF144/DF145/DF146/DF147. DF147 integrates, qualifies and publishes.
- Owner token: df144-e6a340995b1e. Lease released 2026-12-23T06:39:59Z; renewal stopped.
- Baseline pin: research/next f668c49236441474132e17cf0bc7d65d3a42db9d (DF140_COMPLETE DF141_COMPLETE DF142_COMPLETE DF143_COMPLETE
  DF140_DF141_DF142_DF143_INTEGRATED, all leases released), engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.
- Predecessor slot DF140 is READY (53daaaab), released and merged in the pin. No recovery was needed.
- Candidate source: f5cbca2ade6e911226872597102c09f629d0fee6, zeros3.go 15f9f6a75e9d4f64373c399f1ecc4c8328ec9e03, zeros3_df144_test.go
  dace3c861b73a10ca41713a90ebdcab2f32dc95e. The commit after it holds only this report.
- Evidence on that source: focused selection 82 passed in each mode, race, fuzz (`raw/tests.txt`); held-out server run
  (`raw/holdout.md`). `raw/lab.txt` and `raw/compat.txt` name the slightly earlier engines they ran on. No broad gate was run.
- Taken: store feature `journalfold`, FORMAT.json field `journal_fold`, journal record type 13 (runs only), descriptor `ZJM1` version 2,
  magic `ZJR1`, `journal/unseal.pending`, `ZEROS3_JOURNAL_FOLD`, `journal seal -fold`.
- For DF147: regenerate the source map and producer sums on the combined tree; ten new tests and one fuzz target have no recorded cost
  (times in `raw/tests.txt`); the pin was at 9.96% of fast's 10% limit for unrecorded costs. A new record type from DF145 or DF146 needs a
  case in `readFoldRow` and `foldPlan.keep` (README, Contract).
- Nothing pending in this assignment.
