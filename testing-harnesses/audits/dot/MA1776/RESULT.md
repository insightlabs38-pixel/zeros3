# MA1776: real two-level chunk shards are a negative control

DF79 engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Native loose data produced 2,048 chunk files, including 293 unreachable after ordinary deletion and history expiry. Contrast the production `scanChunkFilesTbl` with the streaming `Readdir` comparator from MA1771. Repeat after adding real empty two-level shard directories in the scratch store. All 28 reports exactly matched native file/byte totals and the unreachable split.

| Directory shape | Stock wall ms → streaming | Allocated B stock → streaming |
|---|---:|---:|
| 2,276 actual native directories | 10.86 → 11.69 | 2,696,312 → 2,099,840 |
| 4,225 directories, additional empty shards | 15.74 → 18.70 | 3,566,616 → 3,251,440 |

Small native directories don't have the sort cost of a broad flat manifest leaf. Streaming reallocates less, but it was slower on both native chunk shapes. Keep MA1774 limited to flat manifests rather than extending it to recursive chunk accounting. Assessing physical empty-directory overhead after ordinary GC is a different question.

No engine change. Add the Go test to pinned DF79 and run `go test -short -v -count=1 -run '^TestMA1776ActualLooseChunkShardControl$'`.
