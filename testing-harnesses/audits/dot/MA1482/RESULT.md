# MA1482: stock cache lock vs RWMutex on a prefilled hit path

Two complete binaries built from pinned DF71/72; only the dictionary cache lock and lookup acquire/release differ. 18 matched combinations of 1/2/4 scheduler Ps, 1/32/64 preseeded keys, and 1 or 4 goroutines per P. Five interleaved pairs with rotated executable order. Each timed request checked the exact expected data identity; miss, cold index, file reads, signature, eviction and fairness are outside this benchmark. Both variants still allocate 32 bytes and one allocation per hit in this harness.

The RW variant was faster in all five pairs in 14 of 18 cells. Median paired time ratios were 0.58–0.75× in 17 cells. The 2P/64-key/4-worker-per-P cell reversed: 1.23× in the median and only two pairs faster. Treat this as a microbenchmark sensitivity test, not evidence that signed requests speed up. Cache reads take tens of nanoseconds against much larger decode costs. Do not select the lock change without a concurrent real-request test, including cold writers and eviction pressure. The per-hit allocation is an independent candidate worth locating before changing the lock.

Reproduce with the two eligible builds, supplied test and `go test -run '^$' -bench '^BenchmarkMA1482CachedDictionary$' -benchtime 70ms`. The raw transcript preserves each bracket and observed CPU.
