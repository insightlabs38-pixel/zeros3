# MA894: the large peer-median loss did not reproduce at fixed offered load
16,128 exact signed native reads on DF64+MA879; same planned request timeline in both arms, two bounded workers per stream, no omissions. As well as service timing, recorded request-to-dispatch delay and offered-time-to-result latency. Paired ratios relative to disabled cache; endpoints remain local.

| 8 MiB lane | Total CPU | Peer offered→result p50 / p95 | SST offered→result p95 |
|---|---:|---:|---:|
| 1 ms changing | .572 | .419 / .511 | .241 |
| 1 ms cyclic | .903 | .639 / .796 | .583 |
| 3 ms changing | .640 | .898 / .565 | .433 |
| 3 ms cyclic | .920 | 1.015 / .873 | .980 |

The old 8 MiB changing peer +35% median did not reproduce under these fixed offers. Larger budgets likewise did not show a large loss; across all lanes the largest peer offered-time p95 ratio was 1.050 (16 MiB/1 ms cyclic), and the largest peer median ratio was 1.042. Differences in offered generation, client parallelism, and realized queueing mean this does not prove which mechanism explained MA891. Default remains unselected. [MA896](../MA896/PLAN.md) checks whether requiring demand for *every* insertion avoids cold residency while keeping the real sustained-hot wins, including newly generated peer roots.
