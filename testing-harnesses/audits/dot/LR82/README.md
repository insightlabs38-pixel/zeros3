# LR82 complete: the cache reclaim unit matters more than the victim rule
**LR82_SEGMENTS_WORTH_A_NATIVE_PROTOTYPE; no selected engine change.** An actual 360-range engine trace over generated data, Go source, SQLite source and Yellow Taxi Parquet produced 5,084 disk-cache lookups in one remote bundle group. Whole-file LRU cannot evict the group it is currently extending. At a tight budget it keeps its early pages and cannot make room for later hot pages. Size-aware victim selection cannot fix a lack of eligible victims.

| Authentic-content trace | Whole-file missed bytes | 64-page-group missed bytes | Local write volume |
|---|---:|---:|---:|
| 256 cache slots | 76.17 MB | 31.29 MB (−59%) | 4.20 MB → 31.31 MB (7.46×) |
| 768 cache slots | 56.43 MB | 20.38 MB (−64%) | 12.59 MB → 20.39 MB (1.62×) |

At 768 slots the 256-page groups tied 64-page groups for misses and writes on this trace while requiring six instead of 21 file creations, and six instead of 16 peak open units. The separate physical-file materializer replayed 16 lane/budget cells, verified every cache hit and checked retained bytes after reopening. Peak reported blocks at 768 slots were 12,664,832 B for whole-file versus 12,656,640 B for the 256-page variant, excluding inode/directory costs and physical SSD write amplification. These are local file-layout receipts, not an engine run of segmented eviction.

The independent 19-group native trace reproduced 831 cold writes and 1,981 restart hits under a non-evicting budget. At 256 slots, guarded admission plus 64-page groups reduced modeled missed bytes by 15% and writes by 62%; at 768 slots it increased missed bytes by 6% while cutting writes by 19%. Pure two-touch admission could lose the near-fit warmed working set. Two synthetic seeds each tested one-time scans, repeated scans, shifting hot sets and large reused groups. The full table includes regressions, not just favorable cells.

Next: implement the local segment geometry in an isolated native prototype, preserve remote object identities and per-page authentication, test bounded descriptors and cache cleanup, and compare a wider segment or whole-file fallback with a strict write-volume gate. Do not infer actual remote GETs, RTT or egress savings directly from replayed page misses. The native traces are two capture conditions, not independent production workloads.
