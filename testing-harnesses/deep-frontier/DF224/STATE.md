# DF224 state

- Status: ACTIVE. Contributor slot 1 of group DF224-DF227; DF227 integrates, qualifies and publishes.
- Owner token: df224-1e4c1944b199. Lease until 2026-12-27T08:35:40Z (claimed 2026-12-27T06:15:59Z, renewed 07:05Z).
- Baseline pin: research/next a2580d871c2e4e888d3cf5f89c25d539a144a59b (DF220_COMPLETE DF221_COMPLETE DF222_COMPLETE DF223_COMPLETE
  DF220_DF221_DF222_DF223_INTEGRATED, all leases released), engine blob ac32978f4668135edb6a7102af576b2c78bcff34 (source 82ee840a).
  Gates there (DF223 raw/gate.txt): authority clean 1079 s on 82ee840a; fast failed once on 9b506151 (TestProbe, fixed in test), rerun of that test passed; fast not rerun whole.
- Predecessor slot DF220: READY 686f7295, released, integrated in the pin. No recovery needed.
- Done so far: section 16zs3 (feed, cursors, snapshot, owner scope, mirror, CLI, -changes-keep), zeros3_df224_test.go. Remaining: race and fuzz receipts, affected existing tests, measurements (feed vs listing), docs, report.
