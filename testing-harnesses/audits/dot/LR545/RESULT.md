# LR545 | Restrict scan bypass to the generation writer

Follow-up to LR543: omit cache admission for misses only inside the whole-generation writer. Cached pages still hit, all verified reads run, and point lookup and client listing paths use the incumbent admission. Rebuild a private generation from a real 24,576-object persisted namespace and measure the calibrated old demand set *before* the swap.

| Cache | Verified page reads, stock → bypass | Old demand misses | Allocated bytes | Median build CPU |
|---|---:|---:|---:|---:|
| 1 MiB, calibrated hot pages | 138 → 130 | 6 → 0 | 3,768,200 → 3,603,656 | 5.66 → 7.06 ms |
| Default 32 MiB, actual adoption seeds | 0 → 0 | 0 → 0 | 1,199,880 → 1,199,880 | 5.39 → 5.67 ms |

Within each store, all 14 regenerated files matched exact serialized bytes. All 28 post-swap signed reads returned the original bytes. The write scan can avoid small-cache demand evictions, but distinct build CPU and wall did not improve in this screen; the fitting default cache has no preventable reads. No admission default or production patch selected. Larger-than-default real metadata and concurrent demand are required to revisit this tradeoff; don't extrapolate from the 1 MiB stress test.
