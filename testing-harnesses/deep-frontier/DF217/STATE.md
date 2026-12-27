# DF217 state

- Status: ACTIVE. Contributor slot 2 of group DF216-DF219; DF219 integrates, qualifies and publishes.
- Owner token: df217-c058b44e3cd0. Lease expires 2026-12-27T06:56:07Z.
- Baseline pin: research/next 3d9d7c5f30e5a73841e6654bff88e65ea6563f64 (DF212_COMPLETE DF213_COMPLETE DF214_COMPLETE DF215_COMPLETE
  DF212_DF213_DF214_DF215_INTEGRATED, all leases released), engine blob 57fb5ab3bb14a7bbd6c84ac480afda30296e8156; both gates clean there (DF215 raw/gate.txt).
- Predecessor slot DF213: COMPLETE, READY and released, published at the pin. No recovery needed.
- Mission as chosen: Zarr v3 hierarchies as generations of a file tree (section 16zz3, command `array`, route /_zeros3/v1/array/). No store
  feature, root kind or journal record. Raw identity (the tree's chunks) and logical identity (elements, C order) are kept apart.
- Done so far: metadata and codecs (bytes, transpose, gzip, zstd read and write, crc32c, sharding_indexed), selections, box writes,
  layout changes, diff, check with a digest numpy agrees with, pyramids (stride, mean) with incremental refresh, service, CLI.
  Development code is in zeros3_array.go and moves into zeros3.go before READY. Lab scripts: code/mk.py, edits.py, pyr.py.
- Next: Go tests (round trips, refusals, crash, owners, service), cost map on the pin vs. S3 objects, held-out real data.
