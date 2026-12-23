# DF145 state

- Status: DF145_READY. Contributor slot 2 of group DF144/DF145/DF146/DF147. DF147 integrates, qualifies and publishes.
- Owner token df145-672d7cac98fc: lease RELEASED 2026-12-23T06:37:13Z.
- Baseline pin: research/next f668c49236441474132e17cf0bc7d65d3a42db9d (DF140_COMPLETE DF141_COMPLETE DF142_COMPLETE DF143_COMPLETE
  DF140_DF141_DF142_DF143_INTEGRATED), engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Recovery of DF141 was not needed.
- Candidate: commit 0f7c59fd3394784f1965f415db9a134160946b5c; zeros3.go d2a0c66c0c7aee6ffb500814fa671c609ee23e70,
  zeros3_df145_test.go 5ac81981be87d5c91495645744605d2dfa61d127, zeros3_df143_test.go 6453eeb20d4e3a6571d26d3347c98afa4b92bb7c,
  zeros3_df49_test.go 026661572d7fed7f542672ec6c349ab56310c84c.
- Evidence: raw/tests.txt (15 new and 38 neighbour tests in both storage modes, race, fuzz, 9 deliberate defects), raw/holdout.md,
  raw/holdout-results.md, raw/dev.md. All measurements and tests ran on the engine blob above.
- Known failing until derived data is regenerated: TestDF45ProducerIdentity (stale source hash only; README, "For DF147").
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none. Handoff notes: README.md, "For DF147".
