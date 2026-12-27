# DF220 state

- Status: ACTIVE. Contributor slot 1 of group DF220-DF223; DF223 integrates, qualifies and publishes.
- Owner token: df220-3811a859f74d. Lease until 2026-12-27T05:06:19Z.
- Baseline pin: research/next eaaea2a8b29182db693a14507e014b138e35c0a3 (DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE
  DF216_DF217_DF218_DF219_INTEGRATED, all leases released), engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe (source f096e86d).
  Gates there (DF219 raw/gate.txt): authority clean 1410 s; fast FAILED 1 of 3228 (TestDF159Groups, unchanged protection code). Not a clean fast gate.
- Predecessor slot DF216: READY 7fa4fd64, released, integrated in the pin. No recovery needed.
- Done so far (active checkpoint): referrers API, referrer retention (prune keeps, removal cascades), layout export/import with
  referrers and -platform, `oci graph`, registry TLS (-tls-cert/-tls-key, shared rule and server) and -auth (HTTP Basic, the store's
  credential), owner-scoped registry (-owner; images endpoint below the owner prefix, content by possession). DF198 tests pass.
- Remaining: rebuilt-blob reuse for superseded layers, tests (TLS, auth, owner, platform, layout), lab evidence, docs, report.
