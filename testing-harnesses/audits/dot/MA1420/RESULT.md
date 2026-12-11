# MA1420: dense-index allocation savings survive a drained-body holdout

Compare the qualified MA1418 candidate with stock Finish after draining both arms' submitted body buffers and early syncs, without flushing the partial producer buffer. Both v1/v2, 4,096/8,192/16,384 rows, 80 B and 4 KiB bodies. All 120 full packs were byte-identical within each fixture and passed full proof and index validation.

| 4 KiB records | Finish allocation, stock→slab | Isolated finish direction | Whole build-and-finish |
|---|---:|---|---|
| 4,096 rows | 213.3→13.8 KB in both formats | Faster in 3/5 v1, 4/5 v2 | 1/5 v1, 2/5 v2 faster |
| 8,192 rows | 426.3→13.8 KB in both | 5/5 v1, 3/5 v2 | 3/5 v1, 4/5 v2 |
| 16,384 rows | 852.2→13.8 KB in both | 4/5 v1, 5/5 v2 | 3/5 v1, 4/5 v2 |

The slab allocated less in all 60 pairs across both body widths. Isolated finish was faster in 51/60; whole build-and-finish was faster in 37/60, a mixed result. At the v1 4,096-row wide-body boundary, the largest wall discrepancy appeared before Finish, on the unchanged body path (9.45 vs 13.14 ms median). This argues against attributing the raw whole-build difference to index serialization, but it does not establish an end-to-end win. Keep MA1418 as a tested allocation-focused option and leave deployment/default selection to real workload results. [Full breakdown](summary.log).
