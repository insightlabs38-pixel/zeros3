# MA1763: 4,096-record grouped-status holdout

Use the independently qualified MA1762 engine (SHA in raw/input.log); stock comparator uses the original loop in the same package. Three ordinary native conditions: dense 4,096 pins, 2,457 after expiry, and 351 after heavier retirement. Sixty-four KiB test group target. Nine interleaved pairs per stage; all 54 reports and final bodies after reopen were exact.

| State | Whole status elapsed ms stock → patch | Allocated B stock → patch |
|---|---:|---:|
| 4,096, dense | 7.26 → 3.27 | 4,609,712 → 2,547,400 |
| 2,457, after expiry | 4.68 → 2.38 | 2,764,304 → 1,492,280 |
| 351, sparse/tomb guard | 0.669 → 0.687 | 667,120 → 667,120 |

This validates a roughly 49–55% reduction on the grouped native CLI path, not a serving or whole-storage-report speedup. Small and very tomb-heavy inputs should continue to use the simpler loop.

Apply MA1762 to DF79, add the adjacent test to the full package, then `go test -short -v -count=1 -run '^TestMA1763GroupedStatusScaleHoldout$'`.
