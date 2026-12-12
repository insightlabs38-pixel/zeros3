# MA2172: Reuse a fully equivalent planner summary within one run

Compare both evaluations before copying a report: same graph, selected options, live requirements, referenced components, byte, metadata and transition-write totals and objective, with placement/survivor-weight variants on their original path. Only the report name changes. The optimizer still executes the exact searches and does not replace a different selected plan.

All 40 full plans keep the same layout, costs and selected changes. At each instrumented plan the current/local pair reuses once while the changed global result takes the original computation. Five paired medians:

| Fixture | Allocation | CPU | Wall |
| --- | ---: | ---: | ---: |
| Curl, no cache | 1.110× | 1.000× | 0.990× |
| Curl, warm | 0.997× | 1.017× | 0.997× |
| Zstd, no cache | 0.955× | 1.033× | 1.007× |
| Zstd, warm | 0.885× | 0.900× | 0.904× |

The warm wide fixture improves allocation in all five pairs and CPU/wall in four. "Equivalent state" is a strict fast-path opportunity, not a guarantee of a win across all graphs. Curl cold allocation did not improve and timings outside the warm wide case were mixed. Next holdout clones the same cache state per trial to exclude cache warmup asymmetry.
