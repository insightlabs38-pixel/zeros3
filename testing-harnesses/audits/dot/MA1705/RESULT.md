# MA1705 | Guard block staging with a conservative history-size bound

Compare legacy history gather, unconditional staging and guarded staging on the DF77/78 GC portfolio. The gate uses the persisted historical key count minus every potential overlay change, under the pinned view. If even that lower estimate is below one 512-row block, keep the incumbent gather. No format or locality-observer change.

| Current / historical roots | Allocated B, legacy / unconditional / guarded |
|---|---:|
| 128 / 4 | 236,072 / 276,504 / 235,808 |
| 128 / 33 | 274,496 / 314,808 / 274,496 |
| 256 / 129 | 622,312 / 659,552 / 622,312 |
| 1,024 / 700 | 2,911,720 / 2,717,728 / 2,718,800 |

All 105 exact reports and signed controls match. The guard restores original allocations in small cases without losing the large-case reduction. Sub-millisecond CPU comparisons are variable and are not the recommendation. The clean MA1708 candidate tests retained overlay pruning and exact threshold behavior, not just the favorable medium case.
