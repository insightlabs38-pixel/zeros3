# MA2873 — Allocation and worker factorial on naturally persisted rows

Used 4,352 actual V2 packs, the default resident threshold, and two
automatically generated runs covering 1,114,112 records. Compared
the sealed fence, exact covered-descriptor reserve, compact fresh
local identity workers, and both. Deep verification, all 336 signed
ranges, and the identical MA2869 physical pack tree passed.

| GOMAXPROCS | Arm | CPU | Wall | Allocation |
|---:|---|---:|---:|---:|
| 1 | Reserve | 0.996× | 0.969× | 0.935× |
| 1 | Compact readers | 1.003× | 1.020× | 1.010× |
| 1 | Both | 0.943× | 0.953× | 0.945× |
| 2 | Reserve | 0.973× | 0.974× | 0.935× |
| 2 | Compact readers | 1.013× | 0.754× | 1.010× |
| 2 | Both | 0.977× | 0.708× | 0.945× |

Ratios are paired medians against the sealed fence. With two processors,
the worker arms improved wall in every pair; CPU was mixed, and one
processor did not reproduce the wall gain. [MA2875](../ma2875/PLAN.md)
qualifies allocation reserve only, keeping worker policy separate.
