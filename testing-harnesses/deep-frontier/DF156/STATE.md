# DF156 state

- Status: DF156_READY. Contributor slot 1 of group DF156/DF157/DF158/DF159. DF159 integrates, qualifies and publishes.
- Owner token: df156-ddacf32921ed. Lease RELEASED 2026-12-23T22:02:17Z; renewal stopped.
- Baseline pin: research/next 16ab8f1f80e07d4b36c4376aeb911611d374c025 (DF152_COMPLETE DF153_COMPLETE DF154_COMPLETE DF155_COMPLETE
  DF152_DF153_DF154_DF155_INTEGRATED, all leases released), engine blob 3a9ca639dd7df6047f59a6286b6a68e7cbfae909.
- Predecessor slot DF152 was READY, released and merged in the pin. No recovery was needed.
- Candidate: commit b84d91cee399fe1c70d4cefcd22b02b7aed81a39; zeros3.go e03b66d55548c505720e64107e51fc496607aaf1, zeros3_df156_test.go 31beac11b01e31a337e115251c204f0e33bcbbae.
  The commit after it holds only this file.
- Evidence on that engine: raw/tests.txt, raw/defects.txt. raw/holdout1.jsonl, holdout2.jsonl and dev.jsonl ran on the earlier engines
  code/HOLDOUT.md names; after the second set only comments, the source map and two test hooks changed. raw/compat.txt ran just before those hooks.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Taken: `PROTECT.json` version 2, `<set>/meta/`, `gen-*.zpg`, table magic `ZPT1`, section number 16j2.
- Remaining obligations: none. Handoff notes: README.md, "For DF157, DF158, DF159".
