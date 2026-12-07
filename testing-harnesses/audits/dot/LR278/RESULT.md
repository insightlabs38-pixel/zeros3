# LR278: native wide/narrow uncompressed batch crosses; compressed case does not by 64

Two pinned loops on the same actual native roots and selected MA556, 12,240 exact 4KiB slices, four symmetric cycles, clean baseline aliases retained. Fixed batch sizes 1/4/16/64, localized 32KiB and widely spread through each file. Whole validated reconstruction is compared within the private batch only.

| Actual data | Whole/window CPU at 16 | Whole/window CPU at 64 | Whole/window allocated B at 64 |
|---|---:|---:|---:|
| narrow HAR16 plain | 0.90–0.94× | 0.21–0.25× | 0.29–0.33× |
| wide Gisette1024 plain | 1.53–1.89× | 0.35–0.39× | 0.60–0.63× |
| HAR128 Zstd | 5.08–5.75× | 1.35–1.73× | 1.49–1.50× |

The two plain files meet the fixed ≥15% CPU gate at 64 in both geometries and both masks, all four cycles. Narrow HAR at 16 is close but does not meet that margin; Zstd lost every cycle at 64. No interpolation or generic size threshold. The whole option can still allocate a burst (wide representative ~57 MB) even if summed 64-window allocation is larger. One alias outlier exceeded 2×. No assumption about retained-memory/WAN/remote verification or arbitrary HTTP batching. [Raw protocol](PLAN.md) and [summary](summary.tsv); LR279 compares interval grouping as the stronger practical alternative and fills nearby measured request counts.
