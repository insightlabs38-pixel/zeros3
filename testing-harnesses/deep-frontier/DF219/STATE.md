# DF219 state

- Status: ACTIVE (own slice ready; waiting for DF216_READY, DF217_READY, DF218_READY). Role: integrator of DF216-DF219, sole gate owner and publisher.
- Owner token: df219-9a0df1801a01. Lease expires 2026-12-27T03:18:36Z.
- Baseline pin: research/next 3d9d7c5f30e5a73841e6654bff88e65ea6563f64 (DF212_COMPLETE DF213_COMPLETE DF214_COMPLETE DF215_COMPLETE
  DF212_DF213_DF214_DF215_INTEGRATED, all leases released), engine blob 57fb5ab3bb14a7bbd6c84ac480afda30296e8156. Both gates clean there (DF215 raw/gate.txt).
- Predecessor slot DF215: COMPLETE, released, published at the pin. No recovery needed.
- Own slice: section 16zj5, `zeros3 experiment`, captureAPI 4 (CaptureRequest.experiment); OPERATIONS "Experiments". Tests zeros3_df219_test.go; lab code/, raw/.
- Owner's supplementary item for DF219 (capsules keep historical generations against retention and collection): done (members and parents refuse deletion by number and of trees; retention and prune pass over them).
- Remaining: reconcile DF216 (grouped checkpoint I/O), DF217 (arrays, 16zz3 `array`: use its element identity for the array role), DF218 (corpora: use its manifest for the corpus role; its two supplementary
  items to verify); source map and costs of new tests; fast, then authority; publish; release.
