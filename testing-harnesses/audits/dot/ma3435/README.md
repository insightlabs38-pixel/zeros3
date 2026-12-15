# MA3435: hold a shared-open bundle after timing reverses
Two real physical stores, six matched pairs each. The three lab
optimizations together reduced per-open allocations on both:

| Retained units | Bytes allocated, stock → combined | Warm time | Favorable pairs |
|---|---:|---:|---:|
| 5,632, mixed wide/tiny | 17.36→15.04 MB | 15.91→14.79 ms | 6/6 |
| 8,448, uniformly small | 23.51→20.76 MB | 19.72→21.35 ms | 0/6 |

Allocations favored the combination in all 12 pairs. Signed bodies,
the unit roster and checkpoint state stayed exact in both native
lanes. Do not sum isolated timings or promote the combination as a
default. Keep the qualified standalones. MA3441 measures CPU and GC
under different heap limits on the slower uniform case.
