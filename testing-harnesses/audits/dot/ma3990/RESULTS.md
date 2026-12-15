# MA3990 result on DF110/111

All five size gates (255 B through 1 MiB) matched exact stored
prices and independent writer/decode controls, ordinary and race.
At 1 MiB, medians of seven rotated rounds (two prices per arm):

| Shape | Stock | Bounded pooled | Allocations per pair |
|---|---:|---:|---:|
| Uniform random | 1.181 ms | 1.068 ms | 4 → 0 |
| Near acceptance bound | 1.360 ms | 0.999 ms | 4 → 0 |
| Raw BF16 | 6.241 ms | 6.326 ms | 4 → 0 |
| Repetitive text | 2.725 ms | 2.734 ms | 2 → 0 |

These are isolated pricing measurements, not optimizer or
serving wins. Rotation is not an independent deployment holdout.
Retain the experiment; MA4004 gates exact whole-planner decisions
and tests whether any timing benefit survives integration.
