# LR169: bound extent queries during exact sparse verification

**LIMITED, no runtime default.** MA287's full-data SHA stayed exact and mostly sparse ext4 files were faster, but alternating 4 KiB data/hole extents caused thousands of seek calls. Test an adaptive bound: after 64 extent queries, revert to the ordinary full read for the remaining logical suffix if the observed saving per query is below 32 KiB. No digest shortcut. Early and late fragmentation are deliberately separate fixtures because the decision observes only the prefix.

| 64 MiB warm file | Extent queries always → bound | Bytes read always → bound | Always / bound wall; stock A/A |
|---|---:|---:|---:|
| Alternating 4 KiB | 16,384 → 64 | 32.0 → 63.88 MiB | 1.069× / .977×; 1.008× |
| Sparse islands | 415 → 415 | .81 → .81 MiB | .804× / .791×; .987× |
| Data only at the ends | 4 → 4 | 8 → 8 KiB | .842× / .883×; .952× |
| Early fragmentation, late hole | 8,194 → 64 | 16.0 → 63.88 MiB | .955× / .988×; 1.026× |
| Early hole, late fragmentation | 8,194 → 1,094 | 16.0 → 29.87 MiB | 1.112× / .937×; 1.004× |

Fourteen paired local geometries at 8 and 64 MiB, seven rounds and five arms, with stock one-call SHA as exact oracle. Prefix policies can reduce syscall cost or waste later sparsity. Model is not a basis for cross-filesystem admission: extent accuracy, support, inode stability, and trusted observation source are separate constraints. All counts are user-space payload bytes delivered, not storage traffic or backend allocation.

Do not select an optimization based only on a stat block count or previous receipt. An exact sparse-aware opportunistic adapter might be worthwhile for an explicitly frozen local image format, with a conservative fallback, source-verified extent semantics and real sparse-backup workloads. Already allocated all-zero runs and holes are physically different, even though digests match. [Sources](SOURCES.md) · [Reproduction](REPRODUCE.md).
