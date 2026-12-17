| Lane | Shape | Kept / deferred | Stat probes / preparations | Path | Allocation MB | CPU ms | Wall ms | Wins alloc/CPU/wall |
|---|---|---:|---:|---|---:|---:|---:|---:|
| owner-focus | empty | 0 / 0 | 0 / 0 | stock | 0.000 | 0.002 | 0.001 | - |
| owner-focus | empty | 0 / 0 | 0 / 0 | cached | 0.000 | 0.001 | 0.001 | 0/6/6 |
| owner-focus | tiny | 3 / 0 | 3 / 0 | stock | 0.001 | 0.005 | 0.004 | - |
| owner-focus | tiny | 3 / 0 | 3 / 0 | cached | 0.000 | 0.004 | 0.003 | 8/5/4 |
| owner-focus | dense | 40 / 3560 | 10800 / 2 | stock | 2.305 | 4.050 | 4.024 | - |
| owner-focus | dense | 40 / 3560 | 10800 / 2 | cached | 0.002 | 0.281 | 0.277 | 8/8/8 |
| owner-focus | mixed | 339 / 7853 | 14042 / 2 | stock | 3.004 | 5.712 | 5.609 | - |
| owner-focus | mixed | 339 / 7853 | 14042 / 2 | cached | 0.009 | 0.364 | 0.360 | 8/8/8 |
| owner-focus | prepare-failure | 3 / 0 | 4 / 2 | stock | 0.001 | 0.011 | 0.008 | - |
| owner-focus | prepare-failure | 3 / 0 | 4 / 2 | cached | 0.001 | 0.011 | 0.006 | 7/2/7 |
| owner-race | empty | 0 / 0 | 0 / 0 | stock | 0.000 | 0.007 | 0.004 | - |
| owner-race | empty | 0 / 0 | 0 / 0 | cached | 0.000 | 0.005 | 0.003 | 0/3/8 |
| owner-race | tiny | 3 / 0 | 3 / 0 | stock | 0.001 | 0.037 | 0.026 | - |
| owner-race | tiny | 3 / 0 | 3 / 0 | cached | 0.000 | 0.015 | 0.012 | 8/6/7 |
| owner-race | dense | 40 / 3560 | 10800 / 2 | stock | 2.305 | 89.253 | 88.389 | - |
| owner-race | dense | 40 / 3560 | 10800 / 2 | cached | 0.002 | 0.903 | 0.897 | 8/8/8 |
| owner-race | mixed | 339 / 7853 | 14042 / 2 | stock | 3.004 | 110.808 | 109.748 | - |
| owner-race | mixed | 339 / 7853 | 14042 / 2 | cached | 0.009 | 1.360 | 1.337 | 8/8/8 |
| owner-race | prepare-failure | 3 / 0 | 4 / 2 | stock | 0.002 | 0.064 | 0.061 | - |
| owner-race | prepare-failure | 3 / 0 | 4 / 2 | cached | 0.001 | 0.043 | 0.039 | 5/7/8 |
