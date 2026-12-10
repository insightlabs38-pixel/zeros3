# MA957: the STORED-only worker gate saves allocation on signed fanout

Two independent release fixtures; five paired rounds at GOMAXPROCS 1, 2 and 4. All 720 timed requests returned exact archive bytes and signed 206 range headers on partial reads. Cache seeding caused the timed requests to hit verified body chunks (zero pack-file ReadAts), so this is a native **warm** result only. Report allocation and wall; process CPU was too noisy on the shortest endpoints.

| Fixture | GOMAXPROCS | Lane | Wall ratio | Allocated bytes ratio | Allocations ratio |
|---|---:|---|---:|---:|---:|
| git | 1 | multi-entry | 0.808 | 1.000 | 1.001 |
| git | 1 | single-entry | 1.301 | 1.000 | 1.000 |
| git | 1 | whole-deflate-peer | 1.014 | 0.999 | 1.000 |
| git | 1 | whole-fanout | 1.135 | 1.000 | 0.998 |
| git | 2 | multi-entry | 0.918 | 0.850 | 0.720 |
| git | 2 | single-entry | 0.938 | 0.999 | 1.000 |
| git | 2 | whole-deflate-peer | 0.954 | 1.002 | 1.000 |
| git | 2 | whole-fanout | 0.752 | 0.838 | 0.453 |
| git | 4 | multi-entry | 0.997 | 0.850 | 0.725 |
| git | 4 | single-entry | 0.819 | 0.996 | 1.003 |
| git | 4 | whole-deflate-peer | 1.016 | 0.996 | 1.000 |
| git | 4 | whole-fanout | 0.894 | 0.839 | 0.453 |
| libarchive | 1 | multi-entry | 0.512 | 1.000 | 1.004 |
| libarchive | 1 | single-entry | 0.683 | 1.000 | 0.999 |
| libarchive | 1 | whole-deflate-peer | 1.068 | 1.000 | 1.001 |
| libarchive | 1 | whole-fanout | 1.008 | 1.000 | 0.999 |
| libarchive | 2 | multi-entry | 0.745 | 0.846 | 0.719 |
| libarchive | 2 | single-entry | 1.116 | 1.031 | 1.001 |
| libarchive | 2 | whole-deflate-peer | 0.937 | 0.993 | 1.001 |
| libarchive | 2 | whole-fanout | 0.751 | 0.838 | 0.428 |
| libarchive | 4 | multi-entry | 0.729 | 0.851 | 0.728 |
| libarchive | 4 | single-entry | 0.923 | 0.967 | 0.994 |
| libarchive | 4 | whole-deflate-peer | 0.879 | 1.000 | 1.000 |
| libarchive | 4 | whole-fanout | 0.970 | 0.839 | 0.430 |

At two or four workers, whole STORED fanout consistently uses ~16% less allocated space and 55–57% fewer allocations. Multi-entry ranges use ~15% fewer bytes and 27–28% fewer allocations; DEFLATE whole controls and one-segment effects are not robust latency signals. The one-worker controls did not change allocation. Keep only the raw/STORED gate as a small optional qualification, not a broad worker or backing-I/O change.
