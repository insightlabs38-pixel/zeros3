# DF163 state

- Status: ACTIVE. Integrator and publisher of group DF160/DF161/DF162/DF163.
- Owner token: df163-5cb1a4e5b227. Lease expires 2026-12-24T05:56:44Z.
- Baseline pin: research/next a09ef74d6b356fcd7e999af3d781603c6b284339 (DF156_COMPLETE DF157_COMPLETE DF158_COMPLETE DF159_COMPLETE
  DF156_DF157_DF158_DF159_INTEGRATED, all leases released), engine blob 6e979bc3fb2b6cc7b3405e43341d73991972dd74.
- Predecessor slot DF159: COMPLETE, released, published at the pin. No recovery was needed.
- Merged, each READY on that pin with its lease released: DF160 55ca3522, DF161 d2efdb8c, DF162 fe00edd2.
- Frozen integrated candidate: the commit that holds this line; engine blob 24ce0cc20ce24b858abfdddd02d7885196651f6f.
- Next: `VALIDATE_LOG_DIR=/var/tmp/df163-gate scripts/validate.sh fast`, then `authority`, once each and in this order; receipts to raw/gate.txt; then publish.
  After a lost session look at that directory and for running t1run processes first.
