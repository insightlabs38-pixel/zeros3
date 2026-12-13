# MA2819: maximum scratch sizing in the full pack verifier

**Hold the generic change.** This is a new-base holdout for [MA1188](../MA1188/RESULT.md), not a new design. The same production proof ran on both sides. Across 384 full scans, the pack IDs, encodings, and rows were identical, with matching callback lengths and exact content verified by the original digest checks.

| Workload | Allocated bytes ratio | Paired CPU ratio |
|---|---:|---:|
| Raw small (1,024 rows) | 0.504× | 1.062× |
| Compressed small (8,192 encoded rows) | 0.779× | 1.074× |
| Late maximum raw (24 rows) | 1.000× | 0.807× |
| Mixed-width archive slices (24 raw rows) | 1.000× | 1.058× |

The allocation win repeated in all 12 narrow pairs, but five of six true-compressed pairs were slower. The mixed-width archive ended up entirely raw even when compression was enabled; it is not a compressed wide control. These are verifier-only figures, not signed traffic or full-store speed. Do not replace the existing default. [MA1195](../MA1195/RESULT.md) and [MA1227](../MA1227/RESULT.md) retain the prior narrower serial-buffer alternatives.
