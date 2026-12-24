# DF173 state

- Status: ACTIVE. Contributor slot 2 of group DF172/DF173/DF174/DF175. DF175 integrates, qualifies and publishes.
- Owner token: df173-3dd69e9fba08. Lease until 2026-12-24T19:21:41Z.
- Baseline pin: research/next 11517b73b3262c0389ad43c0fe8b746cecb58ae1 (DF168_COMPLETE DF169_COMPLETE DF170_COMPLETE DF171_COMPLETE
  DF168_DF169_DF170_DF171_INTEGRATED, all leases released), engine blob 2a7608a9575728e0673302e294c4d5ef7aaf299a.
- Predecessor slot DF169: READY 88a0c5dd, lease released, merged in the pin. No recovery needed.
- Candidate: section 4b6 of zeros3.go (codec 15, feature `packtable`: rows of one length from F54, lines of text new), tests zeros3_df173_test.go.
- Rejected in the lab: F54 0003 (untyped columns), string block per column, order-1 sequence predictor, cross-column prediction of binary rows (0-4%).
- Remaining: producer sums, stores over S3, held-out list and runs, context across records, report.
