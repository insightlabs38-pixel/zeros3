# Selection crossover on multipart LIST

The [December 2026 PostgreSQL proposal](https://www.postgresql.org/message-id/179743543271.298767.885410357859984042%40burd.me) motivates batching selection instead of maintaining a heap on every admitted tuple. This is a ZeroS3 ablation, not a port or validation of PostgreSQL's thresholds. Full-array partition has a bounded-depth typed-sort fallback; the small buffered alternative prunes its (2k) window without the database's additional admission filter.

Used the 24,576 matching tuples from the same reopened ext4 fixture as the [cursor audit](multipart-cursor.md). Each sample copies the same pointer set into reusable scratch, selects then sorts the result; it excludes lock-held collection, HTTP and cache maintenance. Correctness uses a reference full sort, same-key upload IDs, empty internal keys, 12 shuffled orders and sorted/reverse inputs.

- Natural map order, k=65: heap **0.476 ms**, partition **0.856 ms**, buffered **1.696 ms**. Keep heap.
- Natural k=1,001: heap **1.402 ms**, partition **1.075 ms**. At k=4,097, beyond the signed HTTP limit, it was 3.105 vs 1.542 ms. A detached-production crossover at large limits is plausible, not established.
- Sorted and reverse: typed full sort ~0.2–0.26 ms, faster than any tested selector. Buffered selection improves on full partition in some large, ordered cases but loses to the incumbent on the ordinary k=65 path.

No default changes from this study. Reuse the [benchmark and oracle](multipart-cursor/selection_test.go.txt) as a root test on the accepted base and the same ext4 fixture, with `GOMAXPROCS=2` and `AUDIT_BENCH_FIXTURE` set. Run `TestAuditPartitionTopEquivalence`, then `BenchmarkAuditMultipartSelection` at `-benchtime=150ms -benchmem -count=3`. See [medians](multipart-cursor/selection-summary.txt) and [raw output](multipart-cursor/selection.log).
