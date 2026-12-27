# DF222 state

- Status: DF222_READY. Contributor slot 3 of group DF220-DF223; DF223 integrates, qualifies and publishes. Report: README.md.
- Owner token: df222-dc778098da23. Lease RELEASED 2026-12-27T04:02:07Z; renewal stopped.
- Baseline pin: research/next eaaea2a8b29182db693a14507e014b138e35c0a3 (DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE DF216_DF217_DF218_DF219_INTEGRATED, all leases released), source f096e86d57896c4b8500f7245541d24ef4c9fa34, engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe.
  Pin gates (DF219 raw/gate.txt): authority clean 1410 s; fast FAILED 1 of 3228 (TestDF159Groups, unchanged protection code). Not a clean fast gate.
- Predecessor slot DF218: READY 6dfb9c41, released, integrated at the pin. No recovery needed.
- Candidate: 58790c5b6b450e6490ab791f59013ec128f1addb, engine blob fbe81973d5e774d93f0802418905b56cd82c3ae8, tests zeros3_df222_test.go b9d2773060e0f0e326eb1634fe5b289aff868c9d. The READY commit changes this file only.
- **Taken:** section 16zj7 (before 16zk), route `/_zeros3/v1/packages` (`/show`, `/verify`, `/diff`, `/export`), discovery `packages` 1, command `packages build|show|verify|diff|export|serve|check`,
  error code `PackageSetConflict` (409, errPackages). No store feature, root kind or journal record.
- **Changed shared code:** server dispatch (before corpus), discovery struct and handler, volErrorCodes, main's command switch and its list; srcmap.py row; docs OPERATIONS and PROTOCOL "Package sets".
- For the integrator: regenerated here: source map, producer source. Not regenerated: test costs (raw/tests.txt has the times). Lab evidence ran on engine blob 897397dd (the candidate but for serve's loopback check).
- Not run, by assignment: fast, authority, any blanket gate. Nothing pending.
