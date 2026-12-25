# DF167 state

- Status: DF164_COMPLETE DF165_COMPLETE DF166_COMPLETE DF167_COMPLETE DF164_DF165_DF166_DF167_INTEGRATED. Published to
  research/next by fast-forward.
- Owner token: df167-31239e6a720e. Lease released at publication, 2026-12-24T09:01:54Z; renewal stopped.
- Baseline pin: research/next 0ab0dc7fa6a5f21f1a4523e0207c39d30c2da0b4 (DF160_COMPLETE DF161_COMPLETE DF162_COMPLETE DF163_COMPLETE
  DF160_DF161_DF162_DF163_INTEGRATED, all leases released), engine blob 24ce0cc20ce24b858abfdddd02d7885196651f6f.
- Predecessor slot DF163: COMPLETE, released, published at the pin. No recovery was needed.
- Merged, each READY on that pin with its lease released: DF164 544fcecc, DF165 aa507488, DF166 94328dcf.
- Source: 5eca372811818d4cafd5141a3dffa188ff823e61, engine blob ca04c184dc20f8353691dccc71b1bb361f26540d; the commit after it holds only this report.
- Gates: validate.sh fast and validate.sh authority passed on it, once each (raw/gate.txt).
- Taken by this group: no format, store feature, section number or route. Command `remote inventory` (DF166); files `remote-cache/pages` and `index`, magic `ZRC2` (DF165); offload report fields
  `reused_objects`, `reused_object_bytes`, `resumed_upload_bytes` (DF167).
- For the next group: 305 of 3277 tests have no recorded cost, 9.3% against fast's limit of 10%. TestDF80Readahead/random fails natively, as on the pin; no gate runs it so.
- Nothing pending.

