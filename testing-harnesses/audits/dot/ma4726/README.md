# MA4726 complete: exact local raw adjacency geometry

On stock DF121/122, real packed objects read back exactly, and every
record-span count matched ordinary and race. Counted only hot local
raw records exactly adjacent in the same packed file. Counts below
are possible request geometry, not measured read calls or I/O.

| Fixture | Native records | Ideal groups at 512 KiB | Ideal groups at 1 MiB |
| --- | ---: | ---: | ---: |
| Medium random | 44 | 7 | 4 |
| Large random | 379 | 52 | 26 |
| Text | 9 | 8 | 3 |
| Repeated | 205 | 36 | 24 |
| Small | 1 | 1 | 1 |

Grouping the eligible records requires no overlap or gaps in planned
body bytes. [MA4734](../ma4734/PLAN.md) measures actual reads separately
and verifies every header, chunk digest, whole SHA and MD5.
No default, device throughput or cold-tier claim.
