# LR489: writer cost against stock parallel repack

Three layouts (stock, full manifest rank, 4 KiB adaptive tiles) on the same existing two-worker encoder. Six counterbalanced rounds per shape with actual staging timer overhead identical in each arm. All 36 layouts had matching pack file bytes and individual codec/stored/logical lengths, exact sampled objects and deep verification. These are local makespan medians; the stage timer covers pack staging, not the rest of the maintenance pass.

| Shape and layout | Stage median | Whole repack median | Allocated bytes |
|---|---:|---:|---:|
| Plain, stock | 342 ms | 431 ms | 63.72 MB |
| Plain, full rank | 323 ms | 403 ms | 64.39 MB |
| Plain, byte tiles | 341 ms | 512 ms | 66.01 MB |
| Rich/history, stock | 438 ms | 533 ms | 85.27 MB |
| Rich/history, full rank | 522 ms | 631 ms | 86.06 MB |
| Rich/history, byte tiles | 413 ms | 511 ms | 87.32 MB |

Byte-tile stages were faster 4/6 pairs in each shape; whole repack was faster 2/6 plain and 4/6 rich. Allocation consistently rose by roughly 2 MB. No robust overall throughput win or default decision. Next test reducing general stage-window retention separately from layout policy.
