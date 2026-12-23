# DF158 state

- Status: DF158_READY. Contributor slot 3 of group DF156/DF157/DF158/DF159. DF159 integrates, qualifies and publishes.
- Owner token: df158-0b6a25e31d0d. Lease RELEASED 2026-12-23T21:45:36Z; renewal stopped.
- Baseline pin: research/next 16ab8f1f80e07d4b36c4376aeb911611d374c025 (DF152_COMPLETE DF153_COMPLETE DF154_COMPLETE DF155_COMPLETE
  DF152_DF153_DF154_DF155_INTEGRATED, all leases released), engine blob 3a9ca639dd7df6047f59a6286b6a68e7cbfae909.
- Predecessor slot DF154: READY 90514f95, lease released, merged in the pin. No recovery is needed.
- Candidate: commit 4c40a8a96959da737fe36ccac5223ad812dd9d22; zeros3.go 14f90cfd51e1f77c9a57c22ade150928c94e938c, zeros3_df158_test.go 6bbd30a08c4a961be1c4ec461e6a2e7f4ca7dbdb.
- Evidence on that engine: raw/tests.txt and the last lines of raw/scale.txt. raw/holdout2.*, raw/mixed.txt, raw/coldmodel.md and the table of raw/scale.txt ran on
  a78e9932, which differs in the import path, encoder table allocation, the source map and rgProducerSource; archive bytes are the same.
  raw/holdout1.* ran on 95892a53, before the order and block size changed.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none. Handoff notes: README.md, "For DF159".
