# MA480: physical rereads verify allocation count, not timer

Rebuilt the exact slab change above the selected MA479 chain. Actual scratch-store Parquet range measurements compare every returned byte, with no derived recipe cache and six samples per width per source in A/B/B/A process order.

| Columns | Baseline → slab allocations/op | Baseline → slab allocated B/op | Observed median µs |
|---|---:|---:|---:|
| 16 | 306 → 306 | 311,989 → 311,989 | 141 → 164 |
| 128 | 675 → 551 | 394,055 → 393,032 | 215 → 305 |
| 1,024 | 3,335 → 2,343 | 1,049,587 → 1,041,396 | 535 → 637 |

The smaller number of allocations repeats through the real store, but the physical elapsed timer is worse in this run, including the unchanged 16-column allocation control. Do not infer a speedup from the earlier in-memory result or ignore this reversal. Focused and race exactness pass. Keep selection open pending the process-CPU follow-up and independent allocation profiles at fixed work.
