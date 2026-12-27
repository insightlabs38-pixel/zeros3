# DF227 state

- Status: COMPLETE. Role: integrator of DF224-DF227, sole gate owner and publisher.
- Owner token: df227-5c4471abc1b0. Lease released.
- Baseline pin: research/next a2580d871c2e4e888d3cf5f89c25d539a144a59b (DF220_COMPLETE DF221_COMPLETE DF222_COMPLETE DF223_COMPLETE
  DF220_DF221_DF222_DF223_INTEGRATED, all leases released), engine blob ac32978f4668135edb6a7102af576b2c78bcff34; tested source 82ee840a.
  Its gates (DF223 raw/gate.txt): authority clean 1079 s on 82ee840a; fast once on 9b506151 failed TestProbe (introduced, fixed in test 82ee840a, rerun pass; fast not rerun). Carried as such.
- Predecessor slot DF223: COMPLETE, released, published at the pin. No recovery needed.
- Own slice: section 16zj9 `zeros3 consume` (stream and feed sources), zeros3_df227_test.go (6 tests: raw/tests.txt), labs raw/lab.txt, raw/feedlab.txt.
- Integrated: DF224_READY caadbcf1 (16zs3), DF226_READY f39101a1 (16zh2), DF225_READY 1dbc2e6c (renumbered 16zh3); reconciliation in README.
  Maps, producer source, 29 test costs regenerated once on the combined tree. Also fixed: the pin's Test map was one line off since 82ee840a.
- Gates on candidate 4c1aa793 (raw/gate.txt): fast PASS (296 s), then authority PASS (1221 s), once each, 0 failing.
- Published on research/next by fast-forward: DF224_COMPLETE DF225_COMPLETE DF226_COMPLETE DF227_COMPLETE DF224_DF225_DF226_DF227_INTEGRATED.
  The publication commit changes only DF227's records. Next group not started here.
