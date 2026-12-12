# LR691: Actual ext4 cost of compacting small idle authority journals

[DisCoGC](https://www.usenix.org/system/files/fast26-bian.pdf) and [HATS](https://www.usenix.org/system/files/fast26-ren.pdf) motivate pricing reclaim and maintenance work independently. Replay six serial append/compact/reopen cycles on real authority records derived from three curl source files. Compare the existing 64 KiB condition, an 8 KiB trigger, and the existing policy plus a two-block minimum estimated gain at smaller sizes. Count actual file blocks and bytes submitted to the native write path during compaction, not device writes.

| Minimum active pre-reclaim payload | Stock after cycle 6 | Early / two-block after cycle 6 | Extra logical compaction writes over six cycles |
| ---: | ---: | ---: | ---: |
| 12 KiB | 48 KiB | 8 KiB | 41,784 B |
| 28 KiB | 64 KiB | 8 KiB | 43,368 B |
| 56 KiB | 8 KiB | 8 KiB | 30,432 B |
| 100 KiB | 8 KiB | 8 KiB | 0 B |

All 72 reopened results preserve exact original objects. At 56 KiB stock also gets back to 8 KiB twice, with 60–64 KiB between; early variants maintain 8 KiB at the cost of more seal/copy events. A minimum of two blocks did not separate the two early variants in these intentionally dead-heavy fixtures. Use a marginal-gain holdout before choosing a policy. No default promotion.

The submitted-byte counter observes group write calls (frames and seal/trailer), not separately created group headers or directory updates. [LR692](../lr692/) distinguishes marginal rewrite thresholds.
