# MA2807: reuse one CRC scratch per native locator batch

Avoid the per-positive-row heap scratch without adding a shared
pool operation for every hit. Create one private scratch lazily
per batched call, retain the standard accelerated CRC and copied
row verification, and leave individual lookup semantics unchanged.
No alteration to the fingerprint spans, fallback, position,
pack checks, row binding or storage layout.

All 4,718,592 paired batch probes matched point lookup descriptors
and exact row counts on frozen native sources. Actual archive and
large fixture payload samples also matched and inputs were unchanged.

| Cohort / hits | Paired batch CPU | Batch allocation vs stock |
|---|---:|---:|
| Archive 100% | 0.737×, 6/6 wins | 0.510× |
| Larger 100% | 0.790×, 6/6 wins | 0.508× |
| Archive 30% | 0.965× | 0.535× |
| Larger 30% | 0.966× | 0.526× |

Miss-only remained near parity; archive allocations were identical.
Same diagnostic binary, not a general request throughput claim.
Qualify exact-owner publishing/lookup paths before sealing a patch.
