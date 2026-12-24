# DF167 state

- Status: ACTIVE. Integrator and publisher of group DF164/DF165/DF166/DF167.
- Owner token: df167-31239e6a720e. Lease expires 2026-12-24T10:32:50Z.
- Baseline pin: research/next 0ab0dc7fa6a5f21f1a4523e0207c39d30c2da0b4 (DF160_COMPLETE DF161_COMPLETE DF162_COMPLETE DF163_COMPLETE
  DF160_DF161_DF162_DF163_INTEGRATED, all leases released), engine blob 24ce0cc20ce24b858abfdddd02d7885196651f6f.
- Predecessor slot DF163: COMPLETE, released, published at the pin. No recovery was needed.
- Own part: built (zeros3.go sections 13g "the staged handoff", recall, stream), tests zeros3_df167_test.go. Held-out run on engine 2b690cba.
- Next: tables, planted defects, report; then merge DF164, DF165 (not READY yet) and DF166 (READY 94328dcf) and run the gates.
