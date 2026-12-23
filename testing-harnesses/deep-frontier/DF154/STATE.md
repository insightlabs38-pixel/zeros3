# DF154 state

- Status: ACTIVE. Contributor slot 3 of group DF152/DF153/DF154/DF155. DF155 integrates, qualifies and publishes.
- Owner token: df154-1accfc22180f. Lease until 2026-12-23T19:44:34Z.
- Baseline pin: research/next 3286e72a1c89402384bf8287989873c138621f45 (DF148_COMPLETE DF149_COMPLETE DF150_COMPLETE DF151_COMPLETE
  DF148_DF149_DF150_DF151_INTEGRATED, all leases released), engine blob 41fabe8c60e7769a411d3dde0321347790e42840.
- Predecessor DF150: READY and released; no recovery needed.
- Built: edit stacks (ZH2, feature hstack1), zeros3.go section 16e1c, zeros3_df154_test.go. Frozen for the held-out run at engine blob
  4fd12743 (commit "engine frozen for the held-out run"); since then only the bound hsPlanRaw and documentation.
- Running (code/batch.sh, table.py): held-out set arrive, then slide and import; then a 90-version scale run, read timings, receipts.
- Left: source map row, producer sums (TestDF45ProducerIdentity), race and fuzz of the focused tests, README, IDEAS, READY.
