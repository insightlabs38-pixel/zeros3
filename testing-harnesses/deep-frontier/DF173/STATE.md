# DF173 state

- Status: ACTIVE. Contributor slot 2 of group DF172/DF173/DF174/DF175. DF175 integrates, qualifies and publishes.
- Owner token: df173-3dd69e9fba08. Lease until 2026-12-24T19:21:41Z.
- Baseline pin: research/next 11517b73b3262c0389ad43c0fe8b746cecb58ae1 (DF168_COMPLETE DF169_COMPLETE DF170_COMPLETE DF171_COMPLETE
  DF168_DF169_DF170_DF171_INTEGRATED, all leases released), engine blob 2a7608a9575728e0673302e294c4d5ef7aaf299a.
- Predecessor slot DF169: READY 88a0c5dd, lease released, merged in the pin. No recovery needed.
- Plan: F54 row records (audit patches 0001+0002) and a new text-table form with typed columns as one codec 15, feature `packtable`. Lab
  prototype of the text form in code/tt.go.txt, ttdec.go.txt (needs 4b3 and 4b5 extracted): dev CSV records 21-70% under the pin's best codec.
- Rejected in the lab: F54 0003 (untyped columns), string block per column, order-1 sequence predictor, cross-column prediction of binary rows (0-4%).
- Remaining: engine integration, tests, held-out list and runs, report.
