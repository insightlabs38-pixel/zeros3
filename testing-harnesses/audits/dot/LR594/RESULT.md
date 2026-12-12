# LR594: clean lifetime boundaries avoid partial-pack copies in ZeroS3 segments

Native DF79. The same 128 distinct 384 KiB values are written through existing small-object segments; 96 then expire while 32 remain. Compare interleaving, expiry-cohort order alone, and that same order with one native rotation at the class boundary. Two independent scratch repeats for each split/unified writer. Expiry uses the existing pruner and offline GC, then native repack. All 384 signed survivor range checks matched after reopen.

| Ordering | Whole-store allocated bytes after GC | Native repack bytes written |
|---|---:|---:|
| Interleaved | 50.57–50.65 MB | 12,608,664 |
| Grouped, no explicit rotation | 16.67–16.72 MB | 12,608,664 |
| Grouped and explicitly rotated | 12.74–12.78 MB | 0 |

Interleaving the same objects kept about 38 MB on disk until repack. Sorting by known lifetime freed the wholly dead full segment, but a small short-lived tail still pinned almost the whole survivor cohort against a rewrite. One boundary rotation removed that extra rewrite. Rotation was test-controlled, not a cost-free prediction; it sealed roughly 3.94 MB at the boundary. Initial allocation was nearly the same (~50.5 MB). Difference after repack is only ~0–49 KiB, underscoring that placement changes when space is reclaimed and which writes are needed, not the encoded contents. Not a throughput claim and not permission to rotate production data.

[RocksDB lifetime partitioning](https://rocksdb.org/blog/2026/06/20/blob-direct-write-partitioned-blob-files.html) is an application policy with TTL hints. [DOGI (FAST '26)](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf) anticipates misclassification cost and uses an oracle only as a bound. Here, ordinary whole-pack GC can be pinned by one surviving chunk, and shared ZeroS3 chunks may outlive their first root. LR595 tests those two failures of perfect classification; a new predictor or default is not justified by LR594 alone.

Reproduce by adding `lr594_test.go` to pinned DF79 and running `go test -short -v -count=1 -run '^TestLR594SegmentLifetimeOrdering$'` with **GOTMPDIR** on ext4.
