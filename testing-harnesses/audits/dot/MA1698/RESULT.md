# MA1698 | Whole GC allocation and verification holdout for MA1697

Native DF77/78 stores with 4,096 live roots and 1,024 stale chunk/manifest pairs. One uses packed publishing with annotations and one uses the existing loose writer. In one interleaved A/B compare stock GC against the complete selected GC portfolio: no leaf path or path-list allocation on dry runs, direct current-root steps with the same validator, and private packed manifest-analysis scratch. No historical direct path is included.

| Layout | Allocated B, stock → portfolio | Allocations | Median CPU | Median wall |
|---|---:|---:|---:|---:|
| Packed | 17,600,680 → 12,043,336 | 72,486 → 62,203 | 38.25 → 29.35 ms | 25.21 → 20.30 ms |
| Mostly-live loose | 30,777,632 → 28,176,024 | 186,656 → 172,277 | 112.54 → 102.21 ms | 78.44 → 70.30 ms |

All 28 complete reports and 28 independently signed survivor responses match. Allocated bytes fell about 32% packed and 8% loose. Warm measurements on these actual fixtures; not isolated device throughput, overall RSS, or reclaimed space. The clean [MA1697](../MA1697/RESULT.md) patch is separately validated with the affected behavior/race tests and both Linux builds.
