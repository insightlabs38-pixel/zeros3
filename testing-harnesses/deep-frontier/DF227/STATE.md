# DF227 state

- Status: ACTIVE (claimed). Role: integrator of DF224-DF227, sole gate owner and publisher.
- Owner token: df227-5c4471abc1b0. Lease expires 2026-12-27T10:37:57Z (renewed about hourly).
- Baseline pin: research/next a2580d871c2e4e888d3cf5f89c25d539a144a59b (DF220_COMPLETE DF221_COMPLETE DF222_COMPLETE DF223_COMPLETE
  DF220_DF221_DF222_DF223_INTEGRATED, all leases released), engine blob ac32978f4668135edb6a7102af576b2c78bcff34; tested source 82ee840a.
  Its gates (DF223 raw/gate.txt): authority clean 1079 s on 82ee840a; fast once on 9b506151 failed TestProbe (introduced, fixed in test 82ee840a, rerun pass; fast not rerun). Carried as such.
- Predecessor slot DF223: COMPLETE, released, published at the pin. No recovery needed.
- Own slice: section 16zj9 `zeros3 consume` (stream and feed sources), zeros3_df227_test.go (6 tests: raw/tests.txt), labs raw/lab.txt, raw/feedlab.txt.
- Integrated: DF224_READY caadbcf1 (16zs3), DF226_READY f39101a1 (16zh2), DF225_READY 1dbc2e6c (renumbered 16zh3); reconciliation in README.
  Maps, producer source, 29 test costs regenerated once on the combined tree. Also fixed: the pin's Test map was one line off since 82ee840a.
- Next: freeze candidate, scripts/validate.sh fast then authority (once each, raw/gate.txt), publish the five markers by fast-forward.
