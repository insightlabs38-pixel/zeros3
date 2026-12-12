# LR589: physical blocks left in empty chunk shards after native offline GC

DF79 engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Real native offline GC on an isolated ext4 scratch store: ingest 4,096 ordinary objects, delete and expire history for seven eighths, verify the remaining 512. Then remove only empty scratch chunk directories with `rmdir`, while nobody is publishing. File bytes, live sets and stored objects are unchanged.

| Measured value after native GC | Before removing empty directories | After |
|---|---:|---:|
| Native chunk directories | 4,225 | 735 |
| ext4 allocated directory bytes | 17,305,600 | 3,010,560 |
| Chunk files / total file length | 512 / 4,454,400 B | 512 / 4,454,400 B |
| Median loose-chunk accounting scan | 17.45 ms | 3.84 ms |

This recovered 14,295,040 directory bytes (13.63 MiB) in the fixture. All 14 scan reports preserved exact totals, and all eight signed surviving range checks after reopen matched. The timings are repeated before/after reads, not randomized independent media runs. `st_blocks` counts directories only; chunk file length is not physical data-file allocation. This is neither full-store reclaimable bytes nor a production patch. Do not remove chunk directories during normal online publication.

No engine change. Add the test to pinned DF79 and run serially on Linux with `TMPDIR` on the filesystem you intend to measure: `go test -short -v -count=1 -run '^TestLR589EmptyShardBlocksAfterOfflineGC$'`.
