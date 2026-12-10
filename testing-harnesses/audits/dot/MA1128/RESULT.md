# MA1128: actual competing roots explain the 4 MiB cliff

**PROMISING with a measured capacity boundary.** Actual signed reads on closed DF67/68, commit `12935983542a73d42cc53c696f36db25150b46e1`, engine blob `69fe59f69f83f946e624d04e9aa0627115785280`. At the same 4 MiB insertion-order FIFO cap, compare four instrumented modes: no typed memo/stock wrapper charge, typed only, charge only, and both. The control is the same reconstructed binary with modes disabled, not a separately built bare upstream. Eight or sixteen signed manifest-backed Concat objects create real root pressure, with no fallback or artificial cache insertion. Normal and race each verified 3,510 exact signed 4 KiB ranges plus deep Verify.

| Aux roots | Full vs disabled, normal allocated bytes | Root hits, full vs disabled | Parquet / SST typed hits, full |
|---:|---:|---|---|
| 0 | 0.388–0.406× | 0 / 0 | 24/27 each |
| 8 | 0.445–0.454× | 16/24 for both | 24/27 each |
| 16 | 0.636–0.649× | **0/48 vs 32/48** | **18/27 each** |

The full stack still held all six typed recipes at the very end at all three pressure levels. That final snapshot hid repeated eviction: the sixteen-root workload reached 440,480 B of root charge after auxiliary loading, then lost useful root and recipe hits. Typed plans without the wrapper charge change hit no typed entries in these rotations, even though some remained at the end. The race build reproduced the exact residency/hit pattern and allocation direction.

Do not claim a clean CPU speedup from this experiment: ordinary paired duplicate controls showed up to ~4× CPU spread. The effect was observable in exact hits and allocated bytes without changing FIFO or capacity. Keep the independently validated patch separate from this experiment. Proceed to scoped MA1129 root charging to see if the lost hits can be recovered without a comparable rise in post-GC live memory.
