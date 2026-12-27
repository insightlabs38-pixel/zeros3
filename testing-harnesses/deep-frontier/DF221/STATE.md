# DF221 state

- Status: ACTIVE. Contributor slot 2 of group DF220-DF223; DF223 integrates, qualifies and publishes.
- Owner token: df221-298df6117882. Lease renewed 2026-12-27T04:31:12Z, expires 2026-12-27T10:31:12Z.
- Baseline pin: research/next eaaea2a8b29182db693a14507e014b138e35c0a3 (DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE
  DF216_DF217_DF218_DF219_INTEGRATED, all leases released; 44 commits FF from 3d9d7c5f, identity clean). Tested source f096e86d57896c4b8500f7245541d24ef4c9fa34,
  engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe. Gates there (DF219 raw/gate.txt): authority clean 1410 s; fast FAILED 1 of 3228 (TestDF159Groups,
  unchanged protection code, not fixed). Not a clean fast gate.
- Predecessor slot DF217: COMPLETE, READY 6e31ed20 and released, published at the pin. No recovery needed.
- Candidate: section 16zf2 of zeros3.go (development file zeros3_actions.go is gone); route /_zeros3/v1/actions, command `zeros3 actions`, discovery `actions` 1.
  Engine blob of the frozen candidate in the next commit; focused tests raw/tests.txt, planted defects raw/defects.txt (8 of 8).
- Measured: A/B of answering blob puts before their chunks leave (raw/ab-send-ahead.jsonl): no gain, not kept.
- code/HOLDOUT.md fixed before the held-out data (cmarkgfm sdists) is fetched.
- Next: held-out rounds (cmark-gfm, code/HOLDOUT.md) and final rounds on brotli and libuv, all 4 arms; life and oracle on the candidate; README; READY.
