# DF220 state

- Status: ACTIVE. Contributor slot 1 of group DF220-DF223; DF223 integrates, qualifies and publishes.
- Owner token: df220-3811a859f74d. Lease until 2026-12-27T05:52:58Z.
- Baseline pin: research/next eaaea2a8b29182db693a14507e014b138e35c0a3 (DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE
  DF216_DF217_DF218_DF219_INTEGRATED, all leases released), engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe (source f096e86d).
  Gates there (DF219 raw/gate.txt): authority clean 1410 s; fast FAILED 1 of 3228 (TestDF159Groups, unchanged protection code). Not a clean fast gate.
- Predecessor slot DF216: READY 7fa4fd64, released, integrated in the pin. No recovery needed.
- Done so far (active checkpoint): referrers API and retention, layout export/import with referrers and -platform, `oci graph`,
  registry TLS and -auth, owner-scoped registry, rebuilt blobs kept (one rebuild per digest). Tests: zeros3_df220_test.go (6 + fuzz),
  focused selection of 40 passes natively and retire-all, targeted race passes. Lab: zeros3_df220_lab_test.go (tag df220lab), raw/.
- Remaining: client script receipts (docker, oras, crane), docs (ARCHITECTURE, OPERATIONS, ZEROS3_PROTOCOL, STATUS), README, READY.
