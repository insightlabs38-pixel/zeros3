# MA4336: deferred exact capacity meets both escape distributions

Count remaining keys once only when output capacity may be
insufficient, rather than predict from eight sample positions.
Signed paths, cursors, standard URL/XML conformance exactly match
in 72 normal / 12 race cells. Four signed pages per timing arm,
six rotated native ordinary rounds.

| Escape distribution | Stock alloc | Exact sample-gated | Deferred exact |
|---|---:|---:|---:|
| Dense | 6.994 MB | 3.455 | 4.044 |
| Sampled only | 2.086 MB | 2.086 | 2.085 |
| All but sampled | 7.100 MB | 7.100 | 3.953 |
| Ordinary long ASCII | 1.948 MB | 1.948 | 1.948 |

Off-sample deferred is 44% less allocation and process CPU
7.25 → 4.64 ms (6/6 faster). It trades some dense savings for
robust coverage; dense still saves 42% allocation, CPU 5.49 →
4.97 ms (4/6). Sparse/ASCII do not show a reliable allocation
change. No wire change or general prevalence claim. MA4352
captures only this factor in a clean standalone candidate.
