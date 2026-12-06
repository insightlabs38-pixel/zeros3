# MA133 complete: file extent can eliminate predictable cache misses
**MA133_QUALIFIED_OPTION, not composed by default.** The hint can rule out a disk slot beyond an observed file end without preparing a full read buffer. It can't certify an in-range slot, so magic, CRC and application proofs are unchanged. The separate-stat control and the fused descriptor-stat candidate are preserved. The fused version reads logical extent and existing allocated-byte accounting from one descriptor stat; successful writes grow the hint. Missing or stale knowledge cannot authorize a cache hit.

| Local filesystem operation | Stock allocated B/op | Fused B/op | Paired time ratio |
|---|---:|---:|---:|
| Known out-of-file miss | 18,432 | 0 | 0.012 |
| Strictly interior sparse miss | 18,432 | 18,432 | 1.054 |
| Intact hit | 18,440 | 18,440 | 1.036 |
| Warm slot write | 56 | 56 | 1.014 |

Confirmation alternated six rounds with a corrected interior-hole cohort. The initial screen had one out-of-file slot mixed into its nominal hole lane; do not infer interior-hole allocation savings from that screen. The fast path is a clear local allocation win on tail misses, but two acquisition panels did not support a general hit/write speedup, and a hot-only tradeoff is plausible. Keep the patch qualified for cold-memory-sensitive workloads rather than investing it into the default chain without a stronger mix.

In three instrumented whole-engine cold/restart acquisitions the hint bypassed 136 operations per run. The prior baseline and candidate each wrote 831 cold slots and issued 233 cold remote GETs, and served 831 persistent hits after restart with zero GETs. These counters validate opportunity and exact completion, not whole-process allocated memory or timing; trace overhead was not included in the microbenchmark. Tests covered growth, reopened short tails, strict interior holes, forgetting, native cold-cache recovery, and 12 race iterations with parallel distinct slots. Standalone build and vet passed; no real WAN or full root suite.
