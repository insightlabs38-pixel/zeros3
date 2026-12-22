# DF138 state

- Status: ACTIVE. Contributor slot 3 of group DF136/DF137/DF138/DF139. DF139 integrates, qualifies and publishes.
- Owner token: df138-9f680a21e390. Lease claimed 2026-12-22T21:06:34Z, renewed 2026-12-22T22:03:41Z, expires 2026-12-23T01:03:41Z.
- Baseline pin: research/next 6a8f18084021014b79f5b379c56c77554baa746e (DF132_COMPLETE DF133_COMPLETE DF134_COMPLETE DF135_COMPLETE
  DF132_DF133_DF134_DF135_INTEGRATED, all four leases released), engine blob 09f279f0e8ef237400e423185b922abaf96ff9e2. No recovery needed.
- Checkpoint 1: joint edit histories in the engine (section 16e1b): envelope `ZH1`, feature `jhist1`, reader, planner offers (jointOpts), group move
  (searchJoint), publication. Dev lifecycles read back exactly and verify -deep clean. Codec tests pass; producer sums and source map not yet final.
- Checkpoint 2 (freeze 1): engine blob 36d65800a562f8ec47769ee9c2321c39bfbbc851, before any held-out measurement. Dev results: raw/ (follows).
- Interfaces allocated here: envelope magic `ZH1`, store feature `jhist1`, plan-cache kind `J`.
- Remaining: held-out sets (code/corpora.tsv; both fetched, unread until measured with the frozen engine), focused suites (code/suite.sh) in both
  modes, race on the DF138 tests, report, READY.
