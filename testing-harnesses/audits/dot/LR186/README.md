# LR186: Compact exact ordinal verdicts, not approximate presence

**Limited; no default.** MA342 gives the reachability scan an exact ordinal domain. Compare dense pointers, a seen bitmap plus sparse positive payload, the split with a second positive guard bitmap, and split promoted globally to dense at 6.25% positive occupancy. Unseen, seen-absent and seen-positive are distinct; no hash fingerprint can change liveness.

Confirmation: three sizes from 4,096 to 262,144 ordinals, seven positive rates, four arms, 252 measured repetitions. Each sample builds from a shuffled permutation and replays that exact permutation. Three-sample medians, largest size:

| Positive | Dense | Split | Split + guard | Promote at 6.25% |
|---:|---:|---:|---:|---:|
| 0% | 4.60 ms / 2.10 MB | 3.01 ms / 33 KB | 2.52 ms / 33 KB | 2.93 ms / 33 KB |
| 0.1% | 3.70 ms / 2.10 MB | 8.22 ms / 52 KB | 5.83 ms / 85 KB | 8.06 ms / 52 KB |
| 1% | 4.71 ms / 2.10 MB | 9.86 ms / 181 KB | 6.85 ms / 214 KB | 10.00 ms / 181 KB |
| 6.25% | 4.18 ms / 2.10 MB | 10.55 ms / 1.22 MB | 8.37 ms / 1.25 MB | 7.25 ms / 3.31 MB |
| 100% | 5.76 ms / 2.10 MB | 46.93 ms / 18.95 MB | 39.62 ms / 18.98 MB | 6.61 ms / 3.31 MB |

At 4,096, zero-positive guarding was slower (38.6 vs 32.3 µs), despite saving 32 KB. Guarding cuts avoidable map probes but cannot erase the cost of scattered positive inserts and lookups; promotion pays for old and new representations in B/op. Preserve the immutable-scope semantics and test a lazy dense table after the first positive, borrowing already allocated per-ordinal state rather than introducing a sparse positive map. Reported allocations are cumulative, not process RSS, and the synthetic model does not measure root I/O, real representation prevalence, or whole maintenance.

Reproduce: GOMAXPROCS=2 GOGC=73 go test -race -v lr186_test.go; then go test -run '^$' -bench '^BenchmarkLR186$' -benchtime=60ms -count=3 lr186_test.go with the same settings. aggregate.py reproduces the confirmation panel. Initial discovery used seed 21 and the original three arms before the guard; confirmation uses seed 113, all four arms. See [primary sources](SOURCES.md).
