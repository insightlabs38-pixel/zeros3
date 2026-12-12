# LR574 | Archive raw proof versus an already-warm chunk cache

Pin the same two archive revisions and verified in-memory indexes as [LR569](../LR569/). Alternate 4 KiB signed reads with the engine cache cleared before each read and with the same trace already warmed into a 4 MiB chunk cache. Time the in-process signed handler, not network or disk devices, over seven pairs of 48 responses. All 2,688 measured signed bodies and the separate warmup responses matched.

| Fixture | Cleared engine cache, time / local bytes: raw → index | Warm engine cache, local bytes: raw → index |
|---|---:|---:|
| rev0 | 3.83 → 1.83 ms / 4.39 → 0.87 MB | 303,356 → 303,356 |
| rev2 | 3.48 → 1.86 ms / 3.78 → 0.90 MB | 531,058 → 531,058 |

Cold loop allocations rose about 43–45% and calls 48→53 / 48→51. The warm data cache erases the byte advantage and produced mixed timing. Setup excluded here and charged separately in LR572/LR575. A distinct proof cache earns a test on working sets that do not fit the whole-chunk cache, not on already warmed repeated ranges.
