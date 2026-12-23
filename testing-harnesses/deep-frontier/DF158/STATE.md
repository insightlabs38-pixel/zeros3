# DF158 state

- Status: ACTIVE. Contributor slot 3 of group DF156/DF157/DF158/DF159. DF159 integrates, qualifies and publishes.
- Owner token: df158-0b6a25e31d0d. Lease expires 2026-12-24T01:17:56Z (renewed by later commits).
- Baseline pin: research/next 16ab8f1f80e07d4b36c4376aeb911611d374c025 (DF152_COMPLETE DF153_COMPLETE DF154_COMPLETE DF155_COMPLETE
  DF152_DF153_DF154_DF155_INTEGRATED, all leases released), engine blob 3a9ca639dd7df6047f59a6286b6a68e7cbfae909.
- Predecessor slot DF154: READY 90514f95, lease released, merged in the pin. No recovery is needed.
- Done: section 15n (`zeros3 archive`): planner, writer, reader, verify, import, Python reader. Works end to end on a mixed store.
- First held-out run read (raw/holdout1.jsonl), order and block size changed after it. Next: second held-out run, scale, report, source map, READY.
