# MA3972: sparse projections survive real signed scope lifecycle

Two actual local signed endpoints, 96 rows in the working scope,
one exact update, both cold caches reset before each paired trial
and then a warm repeat. Nine paired ordinary rotations plus race.
Native growth from 96 to 160 rows promotes the existing entry;
two other scopes evict it as before and a later cold call rebuilds
densely, with exact signed plans throughout. No altered wire,
scope, guard, token or cache-slot count.

| Signed loopback planning | Stock allocation | Sparse allocation | Median elapsed | Elapsed wins |
|---|---:|---:|---:|---:|
| Cold both scopes | 5,152,856 B | 746,184 B | 4.17 → 1.68 ms | 9/9 |
| Warm both scopes | 220,488 B | 220,744 B | 1.12 → 1.03 ms | 5/9 |

About 85.5% less cumulative allocation in this real cold signed
path with no reliable warm speed change. Not a remote deployment
throughput or retained-heap claim. [MA3970](../ma3970/README.md)
is the clean independent sparse patch; strict-hint stack use is
separate until exact composition.
