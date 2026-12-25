# DF163 state

- Status: DF160_COMPLETE DF161_COMPLETE DF162_COMPLETE DF163_COMPLETE DF160_DF161_DF162_DF163_INTEGRATED. Published to
  research/next by fast-forward.
- Owner token: df163-5cb1a4e5b227. Lease released at publication, 2026-12-24T03:19:53Z; renewal stopped.
- Baseline pin: research/next a09ef74d6b356fcd7e999af3d781603c6b284339 (DF156_COMPLETE DF157_COMPLETE DF158_COMPLETE DF159_COMPLETE
  DF156_DF157_DF158_DF159_INTEGRATED, all leases released), engine blob 6e979bc3fb2b6cc7b3405e43341d73991972dd74.
- Predecessor slot DF159: COMPLETE, released, published at the pin. No recovery was needed.
- Merged, each READY on that pin with its lease released: DF160 55ca3522, DF161 d2efdb8c, DF162 fe00edd2.
- Source: 9f1ee3c455c44a45d05fc2e859ab72f67ccd1bf4, engine blob 24ce0cc20ce24b858abfdddd02d7885196651f6f; the commit after it holds only this report.
- Gates: validate.sh fast and validate.sh authority passed on it, once each (raw/gate.txt).
- Taken by this group: store feature `treeweave`; archive feature `woven`; file tree root version 2, extent kind 4; commands `nbd`, `mount`, `checkpoint`, `compose`, `transfer`; `serve -nbd`,
  `-nbd-write`, `-mount`, `-mount-rw`; `/_zeros3/v1/compose`, `/_zeros3/v1/root`, `POST volume/publish?volume=`; discovery fields `compose`, `root_transfer`; section numbers 16z3, 16zb, 16zc, 16zd.
- For the next group: 305 of 3242 tests have no recorded cost, 9.4% against fast's limit of 10%.
- Nothing pending.
