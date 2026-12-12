# MA2228: Guard sparse metadata lookup on persisted locators

Use `df81-offload-sparse-metadata.patch` on original DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`, or use the incremental patch **only** on MA2218 engine `0360170fd550b560797f00ffa1d8bbdb37f70ebb`. Both apply exactly to engine `79091720b36e8ff4eac46c9d5d531d394073fa3f`. The patch keeps the original primary locator and protected-manifest semantics and retains the full scan for resident, graph-backed, or dense manifest views. Sparse means live manifest count no greater than half the stored run rows.

MA2225 matched exact groups and kept IDs with 48% and 63% lower allocation, and paired planning wall ratios of 0.668× and 0.546× on two persisted fixtures. The clean tests additionally verify the dense guard, real apply/readback, and that inline manifest packs remain local. Guarded focus lanes had 48 manifests and 233/807 persisted rows, and the identical stock scan choice was checked against each kept map. No upload latency claim.

Qualification: 7 focused tests, 6 race tests, both Linux builds, producer checks and zero-fuzz full/incremental outputs. Copy `ma2228_test.go` to the source root and use the matchers from MA2218, replacing `MA2218OffloadApplyByteIdentity` with `MA2228SparsePersistedMetadataGuard`.
