# 054: Avoid repeated namespace metadata work

Owner baseline DF135 6a8f18084021014b79f5b379c56c77554baa746e, rolling30 engine a46720319e530fa01271ce0fa23259f8f03093d3, Go 1.27.0 linux/amd64. Revisit MA9-01 with native generation layout and actual check, not a row parser microbenchmark. Source: [Go compiler optimizations](https://go.dev/wiki/CompilerOptimizations) distinguish non-owning map lookup from a conversion used in a storing operation. [Performance Analysis and Tuning on Modern CPUs, optimizing memory accesses](https://github.com/dendibakh/perf-book/blob/main/chapters/8-Optimizing-Memory-Accesses/8-0%20Source%20Code%20Tuning%20For%20CPU.md) motivates removing repeated allocation and loop-invariant work before additional structures.

## The broader one-pass candidate (held)

The candidate shares the existing read+CRC step and invokes payload validation during one structurally checked row walk, retaining structural error precedence and caching only fully successful checks. Seven existing focused namespace cases pass. Compare three generated, valid native generations (25,000 objects, 100,000 objects, 75,000 objects plus 75,000 history rows containing three versions each). The test builds actual namespace pages, verifies row counts against native metadata, then calls the real checker with the page cache disabled for isolated measurement. It is neither a physical cold-open nor full journal replay benchmark. Two interleaved six-trial runs for each stock/candidate on 1, 2, and 4 workers.

| Worker count | 25k object check, ms | 100k object check, ms | 75k + history check, ms |
|---|---:|---:|---:|
| 1 | 4.70 → 3.88 | 16.34 → 17.81 | 62.52 → 45.48 |
| 2 | 2.58 → 2.09 | 10.50 → 10.81 | 33.80 → 25.40 |
| 4 | 2.35 → 1.92 | 8.38 → 6.64 | 20.70 → 24.78 |

Mixed elapsed time, including the larger object-only lane and four-worker history lane, does not yet justify changing the structural walker. Keep the candidate code; isolate its other repeated costs before reconsidering.

## Independent bucket-run accounting

The existing payload checker materializes a bucket name for each object to increment the per-worker map. Normal pages contain ordered keys, frequently long runs under the same bucket. Retain one owned bucket string, count its run, then update the same map on transition and exit. No change to page format, order, full proof, history decoder, cache or structural checking. Even if the same name appears in a later run, its counts add to the same map.

| Workers | 100k time (ms) | 100k allocated bytes | 100k allocations |
|---|---:|---:|---:|
| 1 | 17.71 → 14.10 | 1,928,560 → 337,376 | 101,639 → 2,190 |
| 2 | 11.26 → 8.05 | 2,034,604 → 431,416 | 101,656 → 2,206 |
| 4 | 6.92 → 5.18 | 2,230,568 → 648,512 | 101,686 → 2,240 |

All 108 matched candidate and 108 stock checker calls pass with the expected row counts across the three cohorts and worker counts. Larger history checks also improve: 47.37 → 42.73 ms (1), 31.89 → 28.91 ms (2), and 17.06 → 13.08 ms (4). A 25k case is mixed at two workers (2.29 → 3.07 ms), so do not claim universally lower wall time. The main measured effect is allocation reduction (around 98% fewer allocation events on the object-only 100k check), not general reduction to cold-open latency.

The additional many-bucket holdout and ordinary/retire-all native qualification below were required before promotion. Exact replay patches, negative broad candidate and raw first attempts are retained.

## Many-bucket holdout

Two additional native generation shapes have 512 buckets (16,384 objects and 16,384 one-version history rows) and 1,024 buckets (4,096 objects). These reduce the length of bucket runs, and often place multiple bucket names in one page. All 72 additional matched candidate and stock checker calls agree with actual expected counts; both shapes improve in median elapsed with 1, 2 and 4 workers.

| Workers | 16,384 + history, ms | 4,096 sparse-bucket, ms | 16,384 + history, allocs | 4,096 allocs |
|---|---:|---:|---:|---:|
| 1 | 6.40 → 5.46 | 0.91 → 0.82 | 17,036 → 1,250 | 4,231 → 1,183 |
| 2 | 3.45 → 2.64 | 0.69 → 0.48 | 17,061 → 1,274 | 4,246 → 1,199 |
| 4 | 2.21 → 1.82 | 0.51 → 0.47 | 17,097 → 1,311 | 4,281 → 1,232 |

All trials completed before the subsequent producer-marker generator. No other timed job ran concurrently. These holdouts confirm the allocation and CPU benefit does not require just a few very large buckets. The independent patch applies to pristine DF135 with exact engine 346d259529b74276dd7141c2e6de2d22140e1c3a and patch SHA256 7711ca2c90ad544e97bc58b1e8959c024a4fad0aa52182d458d8d0642747c50a. Native independent DF135 build passed 10/10 ordinary and 10/10 outer-retire focused checks, no skips, including actual namespace generation, journal/checkpoint restart, model history, concurrent consolidation and failure recovery. The narrower bucket-run patch is accepted; broader one-pass remains held. Combined interaction qualification on rolling32 is underway. No full gates.
