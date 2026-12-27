# DF222 state

- Status: ACTIVE. Contributor slot 3 of group DF220-DF223 (DF223 integrates, qualifies and publishes).
- Owner token: df222-dc778098da23. Lease until 2026-12-27T04:53:06Z.
- Baseline pin: research/next eaaea2a8b29182db693a14507e014b138e35c0a3 (DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE DF216_DF217_DF218_DF219_INTEGRATED, all leases released), source f096e86d57896c4b8500f7245541d24ef4c9fa34, engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe.
  Pin gates (DF219 raw/gate.txt): authority clean 1410 s; fast FAILED 1 of 3228 (TestDF159Groups, unchanged protection code). Not a clean fast gate.
- Predecessor slot DF218: READY 6dfb9c41, released, integrated at the pin. No recovery needed.
- Taken: section 16zj7, route `/_zeros3/v1/packages` (`/show`, `/verify`, `/diff`, `/export`), discovery `packages` 1, command `packages build|show|verify|diff|export|serve|check`, error `PackageSetConflict` (409).
- Checkpoint: the section is in zeros3_df222_dev.go until it is moved into zeros3.go. Remaining: tests, lab against plain mirrors, docs, report.
