# LR119: preserve separate digest workers; fix ownership and local reuse separately
**Ordinary PUT topology.** The pipeline computes the same cut list, chunk SHA, whole SHA, and S3-compatible MD5 throughout. Fusing whole SHA and MD5 slowed the 64 MiB real-compressed input: 110 → 134 ms P2 and 92 → 134 ms P4. One chunk worker lost on some P4 lanes. Three rather than six pipeline buffers mostly preserved wall time in the isolated sink and reduced measured allocations after forced GC, but this is not a production concurrency or I/O qualification. Keep the existing scheduling default.

**Verified local multipart.** The serial path uses the stateful known-span cursor, but the pipeline ignores it. A producer-side comparison at an exact absolute start and length preserves increasing cursor order; the old part reader still verifies persisted bytes and the whole SHA is unchanged. In the 48 MiB fixtures, matched spans were 853/853 aligned real, 851/853 shifted real, and 64/192 shifted zeros. These are re-cut matches after reading internal durable part data, never client-supplied proof. With the actual warmed loose CAS and ext4, results were:

| Workload | Native pipeline ms / CPU ms | Serial known | Pipeline known |
|---|---:|---:|---:|
| Aligned release | 70.64 / 130.80 | 89.21 / 89.46 | 61.86 / 96.45 |
| Shifted release | 85.27 / 129.52 | 87.58 / 87.82 | 62.53 / 95.92 |
| Shifted zeros | 73.90 / 135.76 | 116.08 / 117.32 | 67.95 / 119.78 |

Six rotated samples at P4. The isolated counting sink had a mixed time result, indicating the real storage path matters. This batch qualifies the hypothesis, not signed production integration.

**Failure-path ownership.** The availability queue is not a full list of owned buffers. A body read error can leave one producer-owned buffer unavailable for recycling; a sink failure can leave the current writer's buffer and a queued sibling. Measured ownership states stranded 786,432 or 1,572,864 B from the recycler, not permanently leaked heap. Record the acquired buffers independently of scheduling and return each once after workers join. Test actual native early/late read errors, sink failure and success parity before selecting an implementation.
