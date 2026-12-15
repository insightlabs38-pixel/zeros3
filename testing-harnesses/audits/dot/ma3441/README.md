# MA3441: uniform warm-open result depends on memory headroom
Same real 8,448-unit uniform store, six matched comparisons per
soft Go heap limit, exact signed bodies and checkpoint/roster
contents in ordinary and a separate race lane.

| Soft limit | Process CPU, stock → bundled | Candidate CPU wins | GC cycles/open |
|---|---:|---:|---:|
| 24 MiB | 31.50→27.46 ms | 5/6 | 2.67→1.92 |
| 64 MiB | 26.38→24.69 ms | 3/6 | 1.83→1.33 |
| 256 MiB | 22.85→23.59 ms | 3/6 | 1.83→1.50 |

Allocated bytes fell in every pair (about 12%). The constrained
case supports a heap-pressure benefit, not a universal speedup.
Leave the default unchanged and keep the validated standalones.
