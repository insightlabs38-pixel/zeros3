# MA2260: Isolated offload grouping wins do not survive real dry planning
Follow up MA2255 using 384 actual sealed and cold-moved packs backed by
128 keys and three causal versions each. Shrink native pack targets only
to fit this fixture; use real namespace, reachability, ownership lookups,
file mtimes, and planner. Compare normal sort/allocations, short-circuit
sort, a detached large-singleton array, and both. All 56 exact reports and
ordered group digests are equal across arms.

| Fixture | Comparator CPU | Arena CPU | Combined CPU | Arena allocation count |
|--|--:|--:|--:|--:|
| 384 singleton groups | 0.931× | 1.005× | 0.996× | 0.971× |
| 256 groups, 128 multi-pack | 1.140× | 1.048× | 0.971× | 1.000× |

Seven paired rounds. All-singleton comparison got four faster
rounds, not robust enough to prefer it. The arena saved about 383 mallocs
from roughly 13,350 in the all-singleton plan, with unchanged bytes and no
CPU win. The small-pack grouped case does not qualify for the detached
large-singleton arena. Whole-lifecycle or production throughput gain is
not established. Neither change selected.
