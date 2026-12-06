# MA134 complete: segmented cache files work, but not at every budget
**MA134_CONDITIONALLY_EFFECTIVE; qualified prototype, no default or selected-chain change.** Local cache files are split into reclaimable regions. The remote bundle, application verification and global page number in the existing CRC are unchanged. Region width is included in the disposable cache namespace.

| Real-content native replay | Stock remote bytes | 256-page region bytes | Disk writes, stock → regions |
|---|---:|---:|---:|
| 12 MiB cache | 56.73 MB | 20.38 MB (−64%) | 767 → 1,244 (1.62×) |
| 4 MiB cache | 76.19 MB | 34.53 MB (−55%) | 255 → 2,107.5 (8.26×) |

These are two paired acquisitions per cell with identical ordered requests and 360 byte-exact ranges per acquisition. At 12 MiB the 64-page lane had the same traffic and write counts, but 12 retained files/handles versus 3 at 256 pages. On the independent synthetic 12 MiB restart workload, the larger regions reduced GETs from 76 to 61, remote bytes from 4.17 to 3.52 MB and disk writes from 256 to 216, at unchanged useful bytes. Its cold request count and bytes were unchanged. At 4 MiB the smaller 64-page lane moved still fewer remote bytes but wrote 6.73× as often. This fails a 2× write-volume gate and is the reason not to enable the architecture everywhere.

The full prototype passed exact-region reopen, legacy namespace isolation, forgetting one object's regions without touching another, and reclaim within a single growing object. A four-descriptor churn test passed 12 race repetitions without returning wrong bytes; concurrent close-related cache misses remain allowed because this cache is disposable. Native existing disk restart, eviction, handle-bound and integrity tests, standalone build and vet passed. A separately tested equivalent string formatter cut the region-name operation from about 96 ns and two allocations to 47 ns and one allocation at 256 pages; native traffic panels used the original formatter.

Prefer 256-page regions for the measured near-fit workload if integrating behind a justified policy. A broader release would need measured write budgets and additional cohort/endpoint validation. This checkpoint preserves both patch variants, not a claim of real WAN latency or physical SSD write amplification.
