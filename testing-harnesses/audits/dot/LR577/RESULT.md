# LR577: let learned local proofs bypass repeated whole-chunk admission

Baseline: DF77/78 engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`. Test-only, unchanged format. Arm 0 is stock, 1 learns LR576 proofs from already verified complete records, 2 also prefers an available proof on a repeated narrow miss. A whole chunk already cached still wins.

Five interleaved triples × two budgets × four bursts × 72 signed 4 KiB requests: 8,640 exact responses on three pinned ZIP revisions. The 46 learned records charged 14,784 B. Selected medians (each burst has 72 requests):

| Cache/burst | Arm 0 bytes/calls | Arm 2 bytes/calls | Arm 0 → 2 handler ms |
|---|---:|---:|---:|
| 1 MiB, cold (0) | 6,475,011/72 | 4,495,435/75 | 5.75 → 6.82 |
| 1 MiB, repeated (3) | 6,132,000/63 | 1,232,226/68 | 6.00 → 1.56 |
| 8 MiB, cold (0) | 6,054,133/69 | 4,495,435/75 | 5.19 → 5.86 |
| 8 MiB, repeated (3) | 0/0 | 1,232,226/68 | 0.45 → 1.49 |

Bytes are returned by pack files, not physical storage traffic. Proof preference helped under tight cache pressure (80% fewer file bytes in the final burst), but prevented the roomier cache from warming despite the cache-hit-first order. No default or production local proof index is proposed. The next independent check is whether the existing partial path can avoid promotion only for chunks that cannot physically fit in their data-cache shard.

To reproduce, apply `test-only.patch` to the pinned engine, copy the test into the root package, and provide the pinned ZIPs in `../tmp/` as in LR576. Run `go test -short -run '^TestLR577PreferLearnedProofUnderCachePressure$' -count=1 -v`. Test-only in-memory hooks must run serially.
