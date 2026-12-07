# LR153 complete: placement must serve reading and expiry separately

**Frozen universal gate missed.** Compared six layouts over nine verified native snapshot histories at 64/256/1024 KiB, 1,818 model cells. All six plans in every cell have identical logical raw bytes and visit counts. Two holdouts: three closed ZeroS3 Git trees with surrogate object sizes, and seven 12,288-row mixed synthetic versions. The model predicts slab-file opens through a FIFO-8 descriptor cache, transitions, and 4 KiB allocation after aligned trimming. It does not measure elapsed time, blocks, device I/O, or flash writes.

| 256 KiB layout | Git initial opens | Git final KiB | Wide initial opens | Wide final KiB |
|---|---:|---:|---:|---:|
| Global digest order | 3 | 552 | 1,433 | 2,912 |
| Birth then digest | 4 | 524 | 77 | 2,156 |
| Birth then walk | 4 | 516 | 62 | 1,876 |
| Last observed walk | 4 | 484 | 74 | 1,872 |
| Sharedness then walk | 4 | 496 | 52 | 1,880 |
| Root-membership bitmap | 7 | 484 | 63 | 1,872 |

Wide locality wins do not meet the preregistered ≥15% improvement across both holdouts: the three-slab Git baseline already fits FIFO-8. At 64 KiB, Git walk order helps (64→28 opens). At 1024 KiB, it is worse (1→3); wide starts at 7→11. On rolling history, digest-global starts at seven and exact membership fragmentation reaches 132. The exact membership and last-observed policies know only the retained history, not future writes.

No packing default recommended. Preserve the cheap birth-walk control and sharedness for native ext4 verification in MA241. Consider a one-segment-per-small-group floor or budget only after an independent evidence pass, not by moving this test's threshold.
