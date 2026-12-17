# MA4840: one scratch buffer per warm snapshot catalog scan

Decode paths unchanged. Reuse only bytes drawn into a bounded buffer
local to the scan, not any prior check or file data between requests.
The existing per-pass page set and exact per-descriptor hash are
unchanged. Signed reply bytes, legacy/shared/spread page geometries,
DF89 memo and graph checks, DF93 roots, and exact zero/over-limit/shrinking
scratch bounds passed normal and race.

| Warm 96-snapshot roster | Allocation MB A / reuse / B | Elapsed ms A / reuse / B |
|---|---:|---:|
| Ordinary legacy | 25.437 / 0.534 / 25.439 | 6.428 / 1.555 / 6.948 |
| Ordinary shared pages | 32.526 / 0.544 / 32.525 | 9.277 / 1.029 / 8.118 |
| Ordinary spread pages | 32.586 / 0.605 / 32.587 | 10.941 / 1.725 / 10.031 |
| Race legacy | 25.438 / 0.533 / 25.437 | 11.769 / 3.894 / 14.528 |
| Race shared pages | 32.526 / 0.545 / 32.527 | 13.071 / 3.205 / 14.376 |
| Race spread pages | 32.589 / 0.606 / 32.588 | 19.666 / 7.173 / 17.483 |

Reuse won against both rotating controls in all 18 warm wide timing
comparisons. For two snapshots it still allocated less (about 0.28 MB
against 0.55–0.70 MB), but timing was mixed. This is a *warm signed local
catalog* result, not cold scan, retained heap, network deployment, or
whole-engine latency. Standalone qualified code and concurrency/cross
build checks are being tested separately in MA4846.
