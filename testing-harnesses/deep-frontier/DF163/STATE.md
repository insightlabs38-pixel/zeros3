# DF163 state

- Status: ACTIVE. Integrator and publisher of group DF160/DF161/DF162/DF163.
- Owner token: df163-5cb1a4e5b227. Lease expires 2026-12-24T05:21:18Z.
- Baseline pin: research/next a09ef74d6b356fcd7e999af3d781603c6b284339 (DF156_COMPLETE DF157_COMPLETE DF158_COMPLETE DF159_COMPLETE
  DF156_DF157_DF158_DF159_INTEGRATED, all leases released), engine blob 6e979bc3fb2b6cc7b3405e43341d73991972dd74.
- Predecessor slot DF159: COMPLETE, released, published at the pin. No recovery was needed.
- Own part done: compose and root transfer (section 16zd here, to be renumbered: DF162 uses 16zd), tests, held-out runs, docs, README.
- Next: wait for DF160, DF161, DF162 READY with released leases; merge; reconcile (woven extents of DF162 in compose, roots of version 2 in transfer, volumes
  under an NBD writer and trees under a mount as sources); one group fixture; costs of new tests; gates once each; publish.
