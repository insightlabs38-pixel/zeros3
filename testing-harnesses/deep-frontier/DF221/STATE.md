# DF221 state

- Status: ACTIVE. Contributor slot 2 of group DF220-DF223; DF223 integrates, qualifies and publishes.
- Owner token: df221-298df6117882. Lease claimed 2026-12-27T03:00:20Z, expires 2026-12-27T09:00:20Z.
- Baseline pin: research/next eaaea2a8b29182db693a14507e014b138e35c0a3 (DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE
  DF216_DF217_DF218_DF219_INTEGRATED, all leases released; 44 commits FF from 3d9d7c5f, identity clean). Tested source f096e86d57896c4b8500f7245541d24ef4c9fa34,
  engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe. Gates there (DF219 raw/gate.txt): authority clean 1410 s; fast FAILED 1 of 3228 (TestDF159Groups,
  unchanged protection code, not fixed). Not a clean fast gate.
- Predecessor slot DF217: COMPLETE, READY 6e31ed20 and released, published at the pin. No recovery needed.
- Next: read the Go cache (DF175, DF196-DF199) code and the Bazel HTTP cache / REAPI contracts; settle the action-result contract.
