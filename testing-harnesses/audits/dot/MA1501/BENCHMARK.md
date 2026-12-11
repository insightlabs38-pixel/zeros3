# Reproduce the warm read-index benchmark

The common benchmark has two small cache-reset adapters. Install the appropriate supplied source as `ma1501_bench_test.go` (do not install both together):

- DF71/72 stock: use `ma1501_baseline_test.go.txt`; it resets the existing slice and map under the lock.
- MA1501 patched: use `ma1501_candidate_test.go.txt` and `ma1500_test.go`; the latter provides the linked-cache reset from the same qualification.

Build each checkout with Go 1.27.0, then run:
```
GOMAXPROCS=2 go test -run '^$' -bench '^BenchmarkMA1501WarmNativeIndexCache$' -benchtime 120ms -count 1
```
Alternate baseline and candidate order across pairs. Fixtures use temporary native packs and verified local sidecar copies; no remote service or credentials are required.
