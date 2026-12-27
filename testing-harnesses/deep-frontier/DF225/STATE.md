# DF225 state

- Status: ACTIVE. Contributor slot 2 of group DF224-DF227; DF227 integrates, qualifies and publishes.
- Owner token: df225-ad6c59dacc5a. Lease claimed 2026-12-27T06:15:56Z, renewed 2026-12-27T06:50:04Z, expires 2026-12-27T12:50:04Z.
- Baseline pin: research/next a2580d871c2e4e888d3cf5f89c25d539a144a59b (DF220_COMPLETE DF221_COMPLETE DF222_COMPLETE DF223_COMPLETE
  DF220_DF221_DF222_DF223_INTEGRATED, all leases released; FF from eaaea2a8). Tested source 82ee840a634fd01462f0507af8aafb545572fc82,
  engine blob ac32978f4668135edb6a7102af576b2c78bcff34. Gates there (DF223 raw/gate.txt): authority clean 1079 s; fast failed once on TestProbe
  (fixed in the test at 82ee840a, rerun passed; fast not rerun whole). Not a clean fast gate.
- Predecessor slot DF221: COMPLETE, READY c2cc09a0 and released, published at the pin. No recovery needed.
- Done so far: live-graph audit fix (supplementary, 38c28226). Active: `zeros3 stream state` in zeros3_state_dev.go (moves into zeros3.go 16zh2), tests zeros3_df225_test.go.
- Next: planted defects, fuzz of run index, race, lab measurements (full replay vs state vs indexed reads), section move, docs, report.
