# MA1771: stream loose-file totals instead of sorting directory entries

DF79 engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Stable native scratch trees mimic manifest accounting: 128 files, 16,384 files in one directory, or the same number uniformly spread across 256 directories. Known sizes, a live-or-obsolete classification, and a normal symlink to an existing fixture file. Compare stock `filepath.WalkDir`, batches of 256 entries with `ReadDir` then `Info`, and batches of 256 `Readdir` values. Seven interleaved triples; all 63 byte/count tuples exact.

| Tree | Stock wall ms | Batched ReadDir | Batched Readdir | Stock → Readdir allocated bytes |
|---|---:|---:|---:|---:|
| Small | 1.15 | 0.89 | 0.64 | 79,960 → 36,216 |
| Flat | 25.70 | 21.65 | 15.22 | 10,712,240 → 4,565,936 |
| Sharded | 26.89 | 27.06 | 22.64 | 10,909,352 → 4,670,832 |

This is loose-file aggregation only, not a whole-store speedup or evidence that unsorted recursion preserves error ordering under mutation. The stable-tree test doesn't qualify path identity after replacement. A guarded flat-manifest experiment is the next step, rather than replacing the global walker.

No engine patch. Add the test to pinned DF79 and run `go test -short -v -count=1 -run '^TestMA1771StableLooseFileAccounting$'`.
