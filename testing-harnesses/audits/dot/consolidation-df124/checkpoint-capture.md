# Checkpoint metadata capture

Native commit `1e533c4ac1f353933ae0cb32e80bf56992c0d311`. Freeze the owned records under the existing commit/reader locks, with exact slice capacity. Sort bucket names, upload IDs and part numbers at generation serialization, after capture. Existing file order, journal binding, authenticated page references and durable replace are unchanged.

Three same-host stock/candidate/stock brackets on engine `e84fd24ea7f770345b701e1f49ae3a06e3c8c671` and its isolated capture derivative, then exact integration tests on the composed engine. Go 1.27, one Go CPU, actual durable sessions. Timings are medians; full checkpoint timing was noisy. Capture allocation counts include discarding the temporary capture.

| Fixture | Lock-held capture stock → candidate | Capture benchmark malloc bytes stock → candidate |
| --- | ---: | ---: |
| 16 sessions | 10.6 → 4.8 µs | 9,224 → 4,996 |
| 24,576 sessions | 19.7 → 3.7 ms | 17.16 → 2.96 MB |
| 1,024 sessions, eight parts each | 1.94 → 0.80 ms | 2.32 → 1.04 MB |

Both large candidate capture rows beat both stock flanks in all three rounds. The full wide checkpoint allocated 36.26 → 22.07 MB, without a reliable complete-build elapsed win. This is lock-held capture and allocation evidence, not a signed HTTP p95 or throughput claim. The benchmark lives [here](checkpoint-capture-benchmark.go.txt); copy as a top-level `_test.go` in the respective pinned trees and run `go test -run '^$' -bench '^BenchmarkConsolidationCheckpointCapture$' -benchtime 130ms -cpu 1`. [Raw panel](checkpoint-capture-aba.log).

The exact-byte regression deliberately inverts record order and changes live parts, buckets and sessions after freeze; the two generated files still match byte-for-byte. Carried debt, checkpoint adoption and process-cut controls remain in the focused suite. [Receipts](checkpoint-capture.log) · [Cumulative patch](df124-consolidation.patch) · [Independent replay](replay.log)

Final composed engine: 12 ordinary and 11 race groups, six additional ext4 race group runs, two original suites of checkpoint cuts, producer identity, all 55 source-map anchors, and Linux amd64/arm64 builds. Combined qualification is tracked separately from these focused results.
