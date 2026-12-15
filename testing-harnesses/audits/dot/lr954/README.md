# LR954: future expiry is not today's reclaim budget

[ColdMap, ICS 2026 author artifact](https://github.com/minsky922/ColdMap_CBZC)
simulates compaction choices before pricing surviving-zone copies.
[ZARC, DaMoN 2026](https://collaborate.umb.edu/en/publications/zarc-re-inventing-zone-allocation-for-lsms-on-zns-ssd/)
treats an empty-zone reserve separately from placement. [GAZE, SOSP
2026 author lab report](https://oslab.kaist.ac.kr/gaze-rearchitecting-log-structured-filesystem-for-garbage-collection-on-zoned-namespace-flash-storage-accepted-in-sosp-26/)
motivates separating cleanup progress and foreground headroom.
No ZNS latency, policy gain or discard operation transfers here.

Model two independent rewrite cuts, fixed current source and staging
caps, rounded 4 KiB allocation, seven separately compacted packs,
160 seeded release patterns, and exact subset enumeration. Native
MA3918 inspires raw record scale only. Workload and releases are
synthetic; end target is constructed from stock-achievable capacity
so baseline is feasible. Second cut uses actual modeled expiration
for both arms; only first-cut forecasts differ.

| First-cut oracle | Fewer copied bytes | More | Tie | Missed current reclaim floor |
|---|---:|---:|---:|---:|
| Exact future, floor held | 29 | 0 | 131 | 0 |
| Under-predicted release | 12 | 12 | 136 | 0 |
| Over-predicted release | 19 | 2 | 139 | 0 |
| Shifted release to wrong pack | 19 | 21 | 120 | 0 |
| Exact future, floor omitted | 155 | 0 | 5 | 151 |

No second-cut deadline failures in these particular fixtures. A
large hindsight win mostly deferred required first-cut progress.
Use fixed immediate reclaim and bounded staging as hard constraints
for any native follow-up. Use actual authority-pinned prune cuts,
measured allocated blocks and signed survivor parity; do not
predict future liveness from age alone or alter the default.
