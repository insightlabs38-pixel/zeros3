# MA1440: size the reusable metadata buffer only after a first probe

The 13-pack native fixture spans 24 to 4,500 records per pack, with exact live/dead membership and both compressible and seeded incompressible data. Every decision, error and payload-byte count matched the stock arm in 124 comparisons across two scratch variants, six cohort orders/sizes and two caps. A fresh sampler was made each timed pass, so this measures constructor and first-pack cost as well as reuse. No maintenance/recovery policy was exercised.

| Full payload probe cohort | Stock bytes/pass | Eager scratch | Delayed, sized scratch | Delayed faster |
|---|---:|---:|---:|---:|
| One medium pack | 947,733 | 1,209,952 | 947,712 | 3/7 |
| One large pack | 1,424,336 | 1,424,400 | 1,424,400 | 4/7 |
| Two medium packs | 1,130,453 | 1,345,373 | 1,115,997 | 2/7 |
| 13 mixed packs | 2,548,197 | 1,938,354 | 1,848,429 | 6/7 |
| Same 13, large first | 2,537,248 | 2,150,632 | 2,060,712 | 5/7 |

Delayed scratch removed the eager one-pack 262 kB regression and allocated 19–27% less for 13 full probes. Mixed-pass median wall time fell 3–8%, but one- and two-pack timing is not established. The zero-budget control isolates metadata validation; the normal cap still allows the exact stock payload choices. The 4,096-row reuse ceiling bounds retained row/index scratch; oversized layouts are validated normally with temporary storage. No production change in this checkpoint; selective lazy allocation should be qualified separately from reuse.
