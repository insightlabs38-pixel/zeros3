# DF211 state

- Status: DF208_COMPLETE DF209_COMPLETE DF210_COMPLETE DF211_COMPLETE DF208_DF209_DF210_DF211_INTEGRATED. Published to research/next by fast-forward.
- Qualification is clean: `fast` and `authority` on the frozen candidate (raw/gate.txt).
- Owner token: df211-54329efc55ec. Lease RELEASED at publication, 2026-12-26T15:22:59Z; renewal stopped.
- Baseline pin: research/next 55807f47aa3369f86c3105ad7f4abd0c76bc0883 (DF204_COMPLETE DF205_COMPLETE DF206_COMPLETE DF207_COMPLETE
  DF204_DF205_DF206_DF207_INTEGRATED, all leases released), engine blob 367e0d4cf7129644c1a54e30b5a637db4be4da66.
- Predecessor slot DF207: COMPLETE, released, published at the pin. No recovery needed.
- Integrated, each READY on that pin with its lease released, by merge: DF208 cbce02d6, DF209 07ea4201, DF210 e85f4216.
- Source: b91fa0841fb261b02dc81c3cc02abbe16b0a1080, engine blob 13e90f420eedb4c0e3563f9919cbaf2fcf467ae9; the commits after it hold only this report.
- Taken by this group: sections 16za2, 16zj3, 16zy, 16zz; **store feature `treemerge`**, tree root version 4, archive feature `changes`, block codec 3 of such files; routes `tree/diff`, `tree/merge`, `/_zeros3/v1/patch`, export format `changes`;
  commands `workspace`, `patch`, `tree merge|diff`, `volume checkout|changes|export-diff|import-diff`; discovery `tree_api` 2, `compose` 4, `patch` 1, `capture` 3, `changes_from_volume`; bucket names `work-UUID`.
- 306 of the 3145 tests that fast selects have no recorded cost, 9.7% against its limit of 10%: a next group has to add those of its new tests before the gate.
- No successor is started. Of DF211's own mission nothing is pending.
