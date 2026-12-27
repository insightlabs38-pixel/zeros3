# DF226 state

- Status: ACTIVE. Contributor slot 3 of group DF224-DF227 (DF227 integrates, qualifies and publishes).
- Owner token: df226-7200ec6af9da. Lease until 2026-12-27T08:33:01Z.
- Baseline pin: research/next a2580d871c2e4e888d3cf5f89c25d539a144a59b (DF220_COMPLETE DF221_COMPLETE DF222_COMPLETE DF223_COMPLETE DF220_DF221_DF222_DF223_INTEGRATED, all leases released), source 82ee840a634fd01462f0507af8aafb545572fc82, engine blob ac32978f4668135edb6a7102af576b2c78bcff34.
  Pin gates (DF223 raw/gate.txt): authority clean 1079 s on 82ee840a; fast ran once on 9b506151 and failed 1 of 3256 (TestProbe, fixed in the test at 82ee840a, rerun passed, also inside authority); fast not rerun on 82ee840a.
- Predecessor slot DF222: READY c00cdc14, released, integrated at the pin. No recovery needed.
- Done so far: stream read from a place (zeros3.go 16zh), receipts, proofs, holds, consume, consumers, release (zeros3_df226_dev.go, to be moved into 16zh2); tests zeros3_df226_test.go (normal, retire-all, race pass).
- Remaining: lab measurements, move into zeros3.go, docs, source map, producer source, report.
