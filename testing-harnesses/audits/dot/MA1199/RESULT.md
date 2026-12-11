# MA1199: bundled remote plans can repeat GET setup, not just bytes

**Queue a native request coalescing test, not a policy patch.** Repacking
official curl and Pingora archives into smaller records produced 10 and
7 cold packs. Cohort bundling reduced their object counts to 2 and 1.
The read planner nevertheless issued independent groups per local pack
body, even when those groups targeted the same remote object.

| Bundled scope | Native actual GETs | Cold plan groups, split → join | Planned split → join bytes |
|---|---:|---:|---:|
| curl whole | 11 | 11 → 3 | 3,968,917 → 3,870,613 |
| curl interior | 3 | 3 → 2 | 835,584 → 819,200 |
| Pingora whole | 9 | 7 → 1 | 2,941,620 → 2,843,316 |
| Pingora interior | 4 | 3 → 2 | 835,584 → 1,064,960 |

These candidate counts are stateless estimates, not achieved savings.
Shared pending cache fills and demand can change native counts, and
blindly applying the stock logical gap across packs adds 229,376 planned
bytes to the Pingora interior. Preserve stock's within-pack coalescing,
then test a same-remote-object join only for overlapping or adjoining
aligned pages. Use the full-gap join as a negative control and count
actual transfers rather than projecting latency.

Twelve signed responses were exact. Unbundled controls had no
multi-pack object keys, and every prefix was entirely local.
