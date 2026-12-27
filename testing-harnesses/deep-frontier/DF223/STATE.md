# DF223 state

- Status: ACTIVE. Role: integrator of DF220-DF223, sole gate owner and publisher.
- Owner token: df223-57753ade6386. Lease expires 2026-12-27T07:00:18Z.
- Baseline pin: research/next eaaea2a8b29182db693a14507e014b138e35c0a3 (DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE
  DF216_DF217_DF218_DF219_INTEGRATED, all leases released), engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe; tested source f096e86d.
  Its gates (DF219 raw/gate.txt): authority clean 1410 s; fast exit 1, one failure TestDF159Groups (unchanged protection code). Carried, not a clean fast gate.
- Predecessor slot DF219: COMPLETE, released, published at the pin. No recovery needed.
- Own slice: substantively ready (section 16zj7, TestDF223*, FuzzDF223Graph; lab raw/lab.txt). Not yet: reconciliation with peers.
- Merged DF222_READY c00cdc14 (candidate 58790c5b): section 16zj7 is DF222's, mine is 16zj8; role packages over its sets.
- Merged DF220_READY 686f7295 (candidate 3d09b357): releases use its closure (ociClosure), referrers and owner registries.
- Waiting: DF221_READY (active, frozen candidate bb917c2c, its lease to 10:31Z). Poll every 5 min. Actions role prepared locally on that candidate.
- Then: merge each, reconcile roles (DF222 package sets, DF221 action results, DF220 referrers/auth/TLS) with 16zj7, srcmap/producer once,
  costs of new tests, fast, then authority, publish. Supplementary DF223 item: registry vs capsules ownership/retention/recovery.
