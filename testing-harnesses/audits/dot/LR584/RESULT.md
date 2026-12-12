# LR584: native authority-group retention and rewrite cost

[DisCoGC (FAST 2026)](https://www.usenix.org/system/files/fast26-bian.pdf) studies the rewrite cost of reclaiming obsolete bytes in a different log-structured store. [ACOS (FAST 2026)](https://www.usenix.org/system/files/fast26-baron-updated.pdf) separates immutable container compaction from integrity checking. Neither predicts ZeroS3's results. The question here is narrower: what does ZeroS3 trade in physical authority-group bytes when changing its incumbent 0.75 live-fraction compaction trigger?

Pinned DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`, normal native S3 store APIs and authority data, intentionally scaled 8 KiB groups, six write/expiry cycles per cell. 64 new objects per cycle, 16 retained, either clustered at each batch end or striped across the batch; expired versions were pruned before retiring their unreferenced records. Actual filesystem allocation counts group files only (st_blocks × 512). Rewrite traffic is the engine's copied frame bytes, not device-level writes or total GC traffic. Every survivor reopened and verified exactly.

| Layout / trigger | Final physical group space | Cumulative frame bytes copied |
|---|---:|---:|
| Clustered / 0.75 stock | 28,672 | 41,230 |
| Clustered / 0.55 | 28,672 | 17,268 |
| Clustered / 0.35 | 49,152 | 7,596 |
| Striped / 0.75 stock | 24,576 | 41,112 |
| Striped / 0.55 | 28,672 | 17,060 |
| Striped / 0.35 | 57,344 | 8,704 |

0.55 copied 58% fewer frame bytes in this pilot but retained an extra physical block in the striped lane and had one earlier transient 4 KiB increase in both lanes. 0.35 retained substantially more space. Neither result warrants a default change. Larger group and longer-retention holdouts are separate.

The stock threshold is already a test-mutable package variable: add the adjacent Go test to the pinned full root package and run `go test -short -v -count=1 -run '^TestLR584AuthorityGroupRetentionBudget$'` serially on a Linux filesystem with meaningful block accounting. No engine patch is needed.
