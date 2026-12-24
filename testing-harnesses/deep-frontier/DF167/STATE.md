# DF167 state

- Status: ACTIVE. Integrator and publisher of group DF164/DF165/DF166/DF167.
- Owner token: df167-31239e6a720e. Lease expires 2026-12-24T11:40:36Z.
- Baseline pin: research/next 0ab0dc7fa6a5f21f1a4523e0207c39d30c2da0b4 (DF160_COMPLETE DF161_COMPLETE DF162_COMPLETE DF163_COMPLETE
  DF160_DF161_DF162_DF163_INTEGRATED, all leases released), engine blob 24ce0cc20ce24b858abfdddd02d7885196651f6f.
- Predecessor slot DF163: COMPLETE, released, published at the pin. No recovery was needed.
- Merged, each READY on that pin with its lease released: DF164 544fcecc, DF165 aa507488, DF166 94328dcf.
- Frozen candidate: this commit, engine blob ca04c184dc20f8353691dccc71b1bb361f26540d.
- Next: scripts/validate.sh fast, then scripts/validate.sh authority, once each (logs in /tmp/zeros3-validate); then the gate section of README.md, raw/gate.txt, publication.
