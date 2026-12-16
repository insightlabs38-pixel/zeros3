# MA4128: exact frame sizing under soft heap pressure

MA4102 stopped at an unused test import, not a test failure.
This retry removed that import and kept the independent MA4092
final-envelope and residual/literal allocation factors. Stock and
candidate plans and unchanged dry-run journals matched across two
real native planner shapes, all heap targets and ordinary/race.
Four rotated normal comparisons; one race behavior comparison.

| Tensor planner target | Stock → sized allocated MB | Stock → sized GC cycles | Sized paired elapsed wins |
|---|---:|---:|---:|
| Native | 1,017.97 → 910.21 | 26 → 24.5 | 2/4 |
| Go soft 96 MiB | 1,022.73 → 917.40 | 52 → 47 | 3/4 |
| Go soft 192 MiB | 1,013.88 → 906.26 | 26.5 → 24 | 3/4 |

At 96 MiB the tensor ordinary median was 1.684 → 1.404 s.
The mixed planner stayed within about two MB in either direction;
its 96 MiB median was 0.331 → 0.333 s. This supports a tensor
allocation and GC benefit from the already separately sealed MA4092
patch. It does not demonstrate a hard memory limit, RSS, generalized
throughput, or synergy with other sizing changes. No additional engine
patch or change to qualification cadence.
