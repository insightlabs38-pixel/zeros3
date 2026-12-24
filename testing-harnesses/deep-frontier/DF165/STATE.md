# DF165 state

- Status: ACTIVE. Contributor slot 2 of group DF164/DF165/DF166/DF167. DF167 integrates, qualifies and publishes.
- Owner token: df165-bedf1930da48. Lease expires 2026-12-24T09:45:30Z.
- Baseline pin: research/next 0ab0dc7fa6a5f21f1a4523e0207c39d30c2da0b4 (DF160_COMPLETE DF161_COMPLETE DF162_COMPLETE DF163_COMPLETE
  DF160_DF161_DF162_DF163_INTEGRATED, all leases released), engine blob 24ce0cc20ce24b858abfdddd02d7885196651f6f.
- Predecessor slot DF161: READY d2efdb8c, lease released, merged in the pin. No recovery was needed.
- Done: lab (code/), policy screen in code/sim on dev traces, new disk cache (extents, cost credit, one sparse file) with zeros3_df165_test.go.
- Remaining: carry cached pages over a remote rewrite, held-out runs (corpora.tsv `held`), costs, docs, focused tests in both modes, report, hand-off.