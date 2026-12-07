# LR265: scoped eviction produces a measurable local Linux page-cache distinction

**Pass on the owned 32 MiB calibration inode only.** All 20 mirrored pairs returned exact same bytes. Every scoped hint succeeded; all 20 post-hint arms accounted ≥0.8× their requested bytes in process `read_bytes`, and all 20 explicitly primed controls accounted **0 bytes**. No system-wide cache changes.

| Pattern | Demand | Cold/primed median paired wall |
| --- | ---: | ---: |
| Sequential | 4 KiB × 128 | 14.69× |
| Scattered | 4 KiB × 128 | 132.38× |
| Sequential | 64 KiB × 128 | 1.75× |
| Scattered | 64 KiB × 128 | 6.63× |

Large ratios are not ZeroS3 speed results. Sequential readahead read more than demand and cache-advice validation is not proof of uncached underlying SSD or hypervisor media. Process counters alone don't identify which inode contributed bytes to a multi-file read. [LR266](../LR266/PLAN.md) cross-checks per-file residency and engine pack-read receipts, then measures real physical ZeroS3 data. [Method source](https://arxiv.org/html/2611.10398v1), §III-C, describes a similar distinction between requesting eviction and independently observing its effects.
