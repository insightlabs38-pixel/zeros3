# MA4260: sealed-only read-once mask, larger independent record geometries

MA4252 removed physical compaction and improved the exact half-live
sampler in both tested page states. Qualify a standalone pristine
patch only for sealed raw packs with at least one quarter live
records, 32,768–65,536 records authoritatively indexed. Avoid a
broad change to small packs, fully dead, compressed or open
segments. Reconstruct total and sample coordinates from immutable
positions, preserving the random seed/order/duplicate treatment,
budget errors and already-verified read API. Impossible coordinates
fall back to the incumbent rather than inventing a new result.

Use independent real source slices as raw payloads, with unique
index prefixes: pinned ZeroS3 Go source and a pinned Arrow-produced
Parquet input. Vary record lengths by several times the prior
fixture and factored alternating, clustered, quarter, mostly and
all-live patterns. Compare stock digest selection and exact float
bits/read counts/errors before two verified ext4 page-state panels.
Keep existing whole-repack policy controls, normal/race, both
Linux builds and exact patch inverse. Still not a whole-store time
recommendation absent a separate weighted full-repack trial.
