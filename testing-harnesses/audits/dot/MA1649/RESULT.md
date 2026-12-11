# MA1649: confirm the exact digest-map filter in whole opens

Both arms start with the DF77/78 [MA1646](../MA1646/RESULT.md)
workspace patch. Add only MA1647's exact map filter, leaving
list capacity and all record verification alone.

| Shape and open mode | Stock B/open | Filtered B/open | Median CPU |
|---|---:|---:|---:|
| 6,144 units; shared | 12,123,112 | 11,244,704 | 14.62 -> 13.79 ms |
| 6,144 units; owner | 11,875,520 | 11,512,840 | 14.57 -> 14.68 ms |
| Wide-tail 280 units; shared | 3,309,128 | 3,269,448 | 5.54 -> 5.62 ms |
| Wide-tail 280 units; owner | 2,784,500 | 2,754,108 | 6.17 -> 6.31 ms |

Ten interleaved pairs per cell, 80 exact signed GETs on actual
reopened checkpoints. Dense savings survived on both paths,
with a smaller byte improvement in both wide controls. CPU was
not consistently improved. Treat this as an allocation patch,
not a startup latency recommendation. Keep the rejected early
entry sizing out of any clean patch.
