# MA2072: cold signed requests with the verified dictionary view
Use the same exact decoder executable in both arms (MA2067 fallback plus
MA2070 reader, test-controlled view). Five alternating pairs per real release
family. Reopen the store before each arm, then issue nine signed whole
and ranged reads (270 total). All matched exact public source bytes.

| Family | Dictionaries / views in candidate | Median allocation ratio | CPU ratio | Wall ratio |
|---|---:|---:|---:|---:|
| curl | 13 / 4 | 0.960 | 0.984 | 1.029 |
| nginx control | 0 / 0 | 0.996 | 0.939 | 0.932 |
| zstd | 18 / 12 | 0.950 | 0.803 | 0.818 |

Allocation improved in all five curl and zstd pairs, and was near parity
where no dictionary view ran. The sample is small and even the nginx
no-view control varied in CPU, so retain the allocation conclusion, not
a general latency claim. The allocation includes the local HTTP client
and server in one process. No other serving policy change.
