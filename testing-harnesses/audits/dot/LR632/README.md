# LR632: coalescing versus concurrency at equal window bytes

Four rotated signed range replay pairs, using the curl and zstd
source cohorts. Every mode used the same 4 MiB total application
window allowance and the same fsynced reconstruction and pack
verification. All packs matched byte-for-byte across modes.
Application window bytes do not include HTTP and goroutine memory.

| Family, injected range delay | Exact serial | Grouped serial | Exact four workers | Grouped two workers |
| --- | ---: | ---: | ---: | ---: |
| curl, 0 ms | 28.1 ms | 31.7 ms | 26.0 ms | 25.5 ms |
| curl, 15 ms | 158.4 ms | 80.7 ms | 95.0 ms | 77.2 ms |
| zstd, 0 ms | 18.7 ms | 16.5 ms | 13.1 ms | 14.9 ms |
| zstd, 15 ms | 82.5 ms | 60.7 ms | 49.2 ms | 48.6 ms |

GETs respectively were 8/3/16/6 for curl and 4/2/8/3
for zstd. Both grouped layouts transferred 6,616 extra bytes
on curl and 3,464 on zstd, below 0.07%. No speed claim for real
WAN or complete restore. Some delayed parallel pairs had large
outliers; raw receipts retain them. Serial coalescing strongly
reduced request count, while concurrency could win latency at
the price of more requests. Do not widen default concurrency
without a separate real restore and resource measurement.

See PLAN.md for the preconditions and official S3 range limits.
Reproduce on the pinned DF79 package with LR629/lr629_test.go,
LR631/lr631_test.go and this test. Export LR631_CORPUS with the
source archives pinned in LR631/source-sha256.txt, then run
go test -short -v -run '^TestLR632RecallEqualWindowBudget$' -count=1 .
