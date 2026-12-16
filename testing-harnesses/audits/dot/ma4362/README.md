# MA4362: real CMake tree supports the directory prefix-only win

Run the extracted sealed MA4356 function and frozen original on
all 29,126 CMake release paths, empty regular files standing in
for contents that directory discovery never reads. Replay within
each filesystem at identical root lengths, compare every relative
path and order, and check relative/dot/trailing roots. Normal/race.

Six native interleaved rounds, warm directory discovery:

| Filesystem | Stock → patch process CPU | Paired wins |
|---|---:|---:|
| tmpfs | 42.47 → 29.83 ms | 6/6 |
| checkout filesystem | 48.36 → 36.00 ms | 6/6 |

Allocations unchanged, near 11.3 MB for each complete discovery.
This holds the MA4342 win on a real, wider directory topology.
Not a transfer throughput or device-cold claim.
