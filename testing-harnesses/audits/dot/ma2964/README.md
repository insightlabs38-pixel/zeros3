# MA2964 · Combined retained regroup cuts cumulative allocation 79%

This is a matched four-arm comparison, not a sum of earlier
benchmarks. Actual ext4 migration with the unchanged retained
writer and no two-pass option. Five interleaved pairs per arm;
entire grouped tree, reports, syncs and 192 signed ranges match.

| 4,096 many-piece records | Allocated bytes, median | Paired CPU | Paired elapsed |
|---|---:|---:|---:|
| Existing | 143.24 MB | baseline | baseline |
| Validation only | 99.27 MB | 0.811× | 0.906× |
| Write scratch only | 73.47 MB | 0.805× | 0.882× |
| Both | 29.51 MB | 0.788× | 0.952× |

The combined arm allocated less in all five pairs, with 20→5
median GC cycles; elapsed was lower in only three pairs. The
compact 2,048-record lane used 6.0% fewer allocated bytes and
showed no repeatable CPU or elapsed regression. Do not claim a
79% peak-memory or latency improvement. The gate for MA2965
passed; that stage validates one clean patch on the full portfolio.
