# MA275 complete: keep separate whole-body digest workers in pipelined ingest

**NEGATIVE_WITH_EVIDENCE.** In the native pipeline, object SHA and ETag MD5 are independent streaming states. A lab arm performs both in a single worker on each batch, removing one channel consumer without changing the algorithms, chunk boundaries, or bytes. With CPU concurrency available, the two digest lanes can otherwise make simultaneous progress. Measured native stages on a verified logical sink that discards chunks, not a disk or network benchmark.

| Warm-pool exact confirmation | Fused wall / stock | A/A wall | Fused process CPU / stock |
|---|---:|---:|---:|
| 4 MiB, 2 Go Ps | 1.120× | .961× | .974× |
| 4 MiB, 4 Go Ps | 1.430× | .999× | 1.067× |
| 32 MiB, 2 Go Ps | 1.203× | 1.003× | 1.028× |
| 32 MiB, 4 Go Ps | 1.451× | .981× | .991× |

Exact SHA, MD5, chunk references and counts match in every timed call. One-P discovery was near parity; 2-P and 4-P confirmation shows a parallelism loss without a correspondingly large drop in process CPU. Heap stayed comparable after priming; unwarmed pools account for some discovery allocation outliers. No default change. MA273 removes a truly identical SHA on one proven final chunk; this experiment does not justify merging distinct digest workloads in the larger-body pipeline.
