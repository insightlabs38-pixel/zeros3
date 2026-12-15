# MA3492: count-only and reuse share the allocation win
Eight position-balanced four-way native comparisons per corpus/limit.
Full plans, prices and signed reads stayed exact. The earlier normal/
race codec, applied replay and corruption checks remain MA3470/3481.

| Case | Stock A/B CPU median ms | Reuse vs count CPU median ms |
|---|---:|---:|
| curl, 96 MiB | 577 / 561 | 528 vs 535 |
| curl, 3 GiB | 746 / 572 | 529 vs 526 |
| CMake, 96 MiB | 88 / 85 | 79 vs 76 |
| CMake, 3 GiB | 84 / 80 | 77 vs 75 |

Both alternatives used less cumulative memory than both stock arms
in every pair. Curl stayed around 154–155 MB vs 264–269 MB stock;
CMake 24–26 MB vs 43–49 MB. Reuse beat both CPU controls in 7/8
curl pairs at each limit; count did so 5/8 and 6/8. Count won
6/8 head-to-head wall comparisons in CMake at each limit.
The same-run experiment does not show a universal speed winner.

Count-only beat fresh materialization in all six isolated entropy/size
panels (four pairs each). 64/256 KiB are stress controls; native
migration splits at 32 KiB. Advance count-only to independent
MA3496 qualification because it reuses an existing helper without an
extra migrator cache field. Do not stack it with the reuse trial.
