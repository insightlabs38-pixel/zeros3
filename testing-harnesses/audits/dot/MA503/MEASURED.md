# MA503: producer input buffer reductions replicate; prefer the smaller diff
**Promising, not selected yet.** MA493 vs two exclusive paths; six mirrored process runs, four pinned fixtures, three timed encodes per fixture per process. 18 source-mode producer test rows per variant compare exact old/new Stats, checkpoint state, plaintext, units, replay and recipe digests. Seventeen separate Parquet recipe digests also match. Benchmark initial full reconstruction checks each pinned object; every measured encode validates the same recipe and member count. Native 561 Zstd policy admission stays unchanged.

| Pinned Zstd width | Canonical → scaled allocation B/encode | Scaled CPU pair deltas | Direct allocation |
|---|---:|---:|---:|
| 16 | 232,182,013 → 165,401,992 | −54.8%, −16.0% | 165,066,869 |
| 128 | 1,632,290,744 → 1,098,161,061 | −0.3%, −15.9% | 1,095,370,237 |
| 561 (direct-only) | 8,943,476,613 → 6,602,127,946 | −16.0%, −19.5% | 6,590,220,130 |
| 128 plain | 16,844,354 → 16,844,280 | +14.7%, +3.7% | 16,845,150 |

These are cumulative allocated bytes, not peak heap; the wide test uses direct producer replay, not a guarantee of synchronous S3 admission. The simpler scaled buffer removes 26–33% of Zstd producer allocation and leaves streaming behavior and Peek semantics intact. The direct parser saves only ≈0.2% beyond scaled in those cells and rewrites header reading; preserve it without preferring it. As the uncompressed branch never uses the Zstd producer, establish timing drift with [MA508](../MA508/PLAN.md), also checking SST/streaming. [Raw, source, receipts](raw).
