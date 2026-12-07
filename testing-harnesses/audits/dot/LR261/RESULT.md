# LR261: no short metadata cache; adjacency is clustered and workload-specific

1,152 exact physical ranges on three authentic DuckDB HAR files, 30,618 full component SHA and exact primary tuple comparisons. All sampled components resolved to hot packed records after explicit ordinary root publication, compaction and reopen. This run has one resident locator level in each store, so it does not price fixed-run fault or cold remote costs.

At 4 KiB:

| Native file | Same-pack pair / packed fetch: scattered, clustered | Truly adjacent | 16-entry exact hint hits |
|---|---:|---:|---:|
| 16 columns, plain | 89.6%, 87.8% | 24.0%, 29.8% | 12.8%, 5.3% |
| 128 columns, Zstd | 75.8%, 64.3% | 17.2%, 9.6% | 11.3%, 14.2% |
| 561 columns, plain | 56.1%, 68.4% | 23.5%, 36.8% | 10.9%, 10.5% |

All 12 short cells fail the 25% gate (16 slots, best 14.2%). The one-slot hint never hits. Some 64 KiB lanes exceed the 16-slot threshold, but that is a different request regime, not a small-read win. A 1 KiB clustered trace reaches the 30% adjacency threshold in 16 and 561 columns (30.6% and 37.9%); no dispersed short trace does. Only one 4 KiB trace passes. This justifies an adjacency/I/O-only follow-up for the clustered case, not a general cache, locality layout, or eager prefetch.

Same-pack pairs are not assumed contiguous. The modeled ratios count component requests, not physical I/O saved; subsequent translation and payload work may already eliminate the opportunity. Keep exact selection/fallback and sparse range semantics.
