# DF227 state

- Status: ACTIVE (claimed). Role: integrator of DF224-DF227, sole gate owner and publisher.
- Owner token: df227-5c4471abc1b0. Lease expires 2026-12-27T09:01:10Z (renewed about hourly).
- Baseline pin: research/next a2580d871c2e4e888d3cf5f89c25d539a144a59b (DF220_COMPLETE DF221_COMPLETE DF222_COMPLETE DF223_COMPLETE
  DF220_DF221_DF222_DF223_INTEGRATED, all leases released), engine blob ac32978f4668135edb6a7102af576b2c78bcff34; tested source 82ee840a.
  Its gates (DF223 raw/gate.txt): authority clean 1079 s on 82ee840a; fast once on 9b506151 failed TestProbe (introduced, fixed in test 82ee840a, rerun pass; fast not rerun). Carried as such.
- Predecessor slot DF223: COMPLETE, released, published at the pin. No recovery needed.
- Own slice READY (not a marker): section 16zj9 `zeros3 consume` (README), zeros3_df227_test.go (5 tests, normal/race/retire-all: raw/tests.txt), lab raw/lab.txt.
  Also fixed: the pin's Test map in zeros3_test.go was one line off since 82ee840a (toc_check, run by fast, failed); regenerated. Source map has the 16zj9 row (srcmap.py).
- Not yet done (at integration, once): producer source/sums (TestDF45ProducerIdentity fails until then), test costs of new tests, gates.
- Next: wait for DF224_READY, DF225_READY, DF226_READY on the pin (poll every 5 min), then integrate.
