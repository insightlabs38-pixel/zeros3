# MA2708: pair real CLI bundle exports before and after MA2707

The exact MA2700 and MA2707 Linux amd64 executables export the
same snapshots from one warm local store: 1,900 real CMake 4.3.5
members, four controlled large bodies, and one additional 81 KiB
object for the small-change case. Every timed run includes CLI
startup, open, plan, coding, writing and atomic publication. File
digest and JSON stats are checked outside each timed subprocess.

| Export | Output bytes | Wall median before → after | Paired wall ratio / wins | Paired CPU ratio |
|---|---:|---:|---:|---:|
| Full, raw | 4,917,316 | 52.02 → 40.05 ms | 0.767 / 7 of 8 | 0.795 |
| Full, auto | 2,155,461 | 75.69 → 63.09 ms | 0.848 / 8 of 8 | 0.818 |
| Unchanged delta | 532 | 29.28 → 24.56 ms | 0.827 / 7 of 8 | 0.834 |
| Small change delta | 84,157 | 43.36 → 36.62 ms | 0.844 / 5 of 8 | 0.827 |

All 64 timed exports matched their reference SHA-256 and complete
JSON stats. Separate warmups excluded from timing. The paired
medians show 15–23% lower elapsed time and 17–20% lower CPU on
this fixture; the small-change wall wins are less consistent.
This is one local workload and does not predict remote results.
