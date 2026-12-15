# MA3354: published-table prune planning holdout

1,024 keys and five historical rows per key, published and
reopened. Exact plans across all four arms; medians of eight
samples per mode. Each cell is allocated bytes / elapsed µs.

| Plan | Stock | MA3345 guard | Ordered | Ordered + validated count |
|---|---:|---:|---:|---:|
| Fully protected | 2,129,912 / 1,531 | 2,080,760 / 1,352 | 1,769,928 / 961 | 504 / 316 |
| Two per key | 2,408,440 / 1,327 | 2,408,440 / 1,349 | 2,220,136 / 1,121 | 2,220,184 / 1,117 |
| All 5,120 | 2,826,232 / 1,495 | 2,826,232 / 1,440 | 2,637,928 / 1,190 | 2,637,976 / 1,200 |

The ordinary control preserved old history while a real write
and checkpoint swap published a new generation. Race reproduced
both old and new views. The wire, journal, and storage formats
are unchanged. Time is fixture-specific. [MA3355](../ma3355/README.md)
details validator equivalence; [MA3362](../ma3362/PLAN.md) is the
clean standalone DF103 gate.
