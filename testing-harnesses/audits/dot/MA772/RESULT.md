# MA772: Checkpoint validation fusion and bucket tally — HOLD

Exact DF63, native checkpoints of 2,880 real names (one bucket, 32 buckets, and four buckets with depth-three history), plus a verified journal suffix. All modes agreed with full replay on current roots, history and bucket metadata. Nine interleaved rounds, three opens per lane, OpenStore read-only warm cache, GOMAXPROCS=2, automatic GC off during measurement.

| Native open | Fused + runs CPU | Allocated bytes | Allocation count |
|---|---:|---:|---:|
| One bucket | 0.928 | 0.985 | 0.239 |
| 32 buckets | 0.924 | 0.984 | 0.275 |
| History-heavy | 0.945 | 0.987 | 0.276 |
| History replay, no checkpoint | 0.997 | 1.000 | 1.000 |

Run-based bucket aggregation drove nearly all allocation-count savings; fusion alone was neutral or worse. The combination **missed** the predeclared 8% CPU / 5% bytes gate on all three shapes. Do not port. Narrow, separate normal-GC confirmation may be worthwhile because the object-count reduction is large and repeatable while CPU is noisy. The trial did not change CRC, structure, payload or hash checks. No candidate patch.
