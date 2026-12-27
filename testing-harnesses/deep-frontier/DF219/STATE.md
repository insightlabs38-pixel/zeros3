# DF219 state

- Status: ACTIVE (frozen integrated candidate; gates next). Role: integrator of DF216-DF219, sole gate owner and publisher.
- Owner token: df219-9a0df1801a01. Lease expires 2026-12-27T04:20:22Z.
- Baseline pin: research/next 3d9d7c5f30e5a73841e6654bff88e65ea6563f64 (DF212_COMPLETE DF213_COMPLETE DF214_COMPLETE DF215_COMPLETE
  DF212_DF213_DF214_DF215_INTEGRATED, all leases released), engine blob 57fb5ab3bb14a7bbd6c84ac480afda30296e8156. Both gates clean there (DF215 raw/gate.txt).
- Predecessor slot DF215: COMPLETE, released, published at the pin. No recovery needed.
- Integrated, each READY on the pin with its lease released, by merge: DF216 7fa4fd64 (candidate 506fc43f), DF217 6e31ed20 (50e2652a), DF218 6dfb9c41 (08c53d7f).
- Frozen candidate: f096e86d57896c4b8500f7245541d24ef4c9fa34, engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe. Source map, producer source and costs of the group's 38 new tests are current. Changes of zeros3.go or a test from here on invalidate the gates.
- Gates: scripts/validate.sh fast, then scripts/validate.sh authority, once each, sequentially; evidence to raw/gate.txt.
- Then: README's integration sections, publication by fast-forward to research/next, lease release.
