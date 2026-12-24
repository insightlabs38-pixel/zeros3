# DF174 state

- Status: ACTIVE. Contributor slot 3 of group DF172/DF173/DF174/DF175. DF175 integrates, qualifies and publishes.
- Owner token: df174-716d1df8e3d6. Lease until 2026-12-24T20:22:49Z.
- Baseline pin: research/next 11517b73b3262c0389ad43c0fe8b746cecb58ae1 (DF168_COMPLETE DF169_COMPLETE DF170_COMPLETE DF171_COMPLETE
  DF168_DF169_DF170_DF171_INTEGRATED, all leases released), engine blob 2a7608a9575728e0673302e294c4d5ef7aaf299a.
- Predecessor slot DF170: READY 3d50e1ca, lease released, merged in the pin. No recovery was needed.
- Done: exact DEFLATE matchers (zlib 4-9, Chromium, Go to 1.26, miniz) as unit codec 5, Go and miniz header builders, store feature
  `dflexact`; every development stream round-trips, recipes 2-6% to about 0.1% of the stream.
- Done too: ZIP analysis kept in the plan cache; tests in zeros3_df174_test.go. The serving default keeps containers raw by its own read prices (measured, right).
- Next: multi-member gzip through the ZIP segment table; replay prices; held-out set; report.
