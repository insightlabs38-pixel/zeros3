# MA1282: same sidecar overlap with one Go worker

Identical MA1277 binary inputs and test, but client and separate
loopback origin both forced to `GOMAXPROCS=1`. All 54 valid offloads and
exact signed reads passed. Six interleaved triples per cohort.

| Lane | File late / snapshot late / overlap median completion, ms | Overlap faster than snapshot late |
|---|---:|---:|
| 0.93 MiB | 9.05 / 8.30 / 8.65 | 2/6 |
| 15.0 MiB | 121.81 / 141.29 / 117.97 | 4/6 |
| 15.0 MiB, +3 ms per origin request | 136.35 / 151.88 / 132.22 | 5/6 |

Overlap still hides local proof from the publication stage; it is
not free on one worker. Wide median PUT moved 55.34 → 82.87 ms, and
delayed PUT 67.30 → 84.11 ms, versus the same snapshot late. Wide
undelayed completion ranged from 0.29× to 1.024× in paired ratios;
the delayed lane had one 2.81× regression. Do not import the much
stronger two-worker result to smaller CPU budgets or small packs.
One Go worker is not equivalent to a 1-CPU cgroup or affinity mask.
No default change. Foreground experiments are tracked separately.

Reproduce with the exact MA1277 sources and the command in `run.sh`.
