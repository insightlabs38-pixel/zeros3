# MA3944: hold metadata dictionary reuse as a general change

Compared stock fresh per-leaf dictionaries, reset with cleared
references, and reset only when the dictionary slice capacity is
≤32. All arms preserved canonical page/leaf order, exact roots,
sparse edit and forced-cut behavior, and real checkpoint/snapshot
checks ordinary/race. Original scalar prefix and key lifetimes
were unchanged. Nine interleaved complete tree builds.

| Content-type distribution | Stock bytes | Reset bytes | Bounded reset bytes |
|---|---:|---:|---:|
| Real repository paths, extension-based types | 138,944 | 136,608 | 136,872 |
| One repeated type | 1,032,464 | 1,014,544 | 1,014,496 |
| Eight types | 1,535,120 | 1,501,264 | 1,501,040 |
| 128 repeating types | 2,192,184 | 1,658,408 | 2,192,200 |
| Unique type per key | 2,354,024 | 1,796,080 | 2,354,024 |

Unbounded reset saved 24% on the two very diverse synthetic
controls, but elapsed improved only 4/9 on unique types and 4/9
on real repository paths. The bounded variant misses the diversity
gain. Do not add either to the standalone prefix/scratch candidates.
A larger explicit cap is worth testing only with a real workload
that has that much content-type diversity; no broad storage claim.
