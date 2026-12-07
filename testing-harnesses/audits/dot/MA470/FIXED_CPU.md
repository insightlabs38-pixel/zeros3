# MA470: bound the work, not the benchmark time

**Compressed staging not selected.** Seven exact producer inputs were replayed as baseline, raw-only page assembly (MA465), or reuse of compressed V1 staging (MA470). On Linux with one page worker, each measured repeat decoded eight times using process CPU time, collecting before each repeat and disabling GC only within the measured interval. The unit test asserts the interval incurred no collection. There are 84 samples per variant. MA465's and MA470's prior end-to-end tests are the byte-exact oracles; this CPU probe writes to a sink and is not a further exactness count.

| Native replay fixture | Baseline CPU µs | Raw-only CPU µs | Staging CPU µs | Baseline / raw-only / staging allocated bytes |
|---|---:|---:|---:|---|
| PyArrow uncompressed | 581 | 572 | 541 | 1,373,776 / 1,194,656 / 1,373,808 |
| Nullable uncompressed | 233 | 235 | 237 | 500,584 / 430,952 / 500,616 |
| Snappy V1 | 3,628 | 3,442 | 3,369 | 4,966,280 / 4,966,280 / 4,940,504 |
| Nullable Snappy | 476 | 535 | 471 | 861,296 / 861,296 / 808,464 |
| LZ4 raw | 3,372 | 3,479 | 3,667 | 4,645,169 / 4,645,169 / 4,619,393 |

Medians are pooled across two invocations; raw logs preserve repetitions and two additional controls (Snappy V2, Zstd V1). Unchanged paths shifted too, so these timings do not establish a general speedup. Staging still hurts the measured LZ4 path while its saving was only 25.8 kB (0.55%) there. Raw-only reliably removed 13–14% of allocated bytes on the two correct-scope inputs, with near-flat CPU on both; qualify its small patch separately on the selected source. CPU ≠ end-to-end latency. Copy this file's two accompanying Go tests plus MA465/ma465_parquet_finish_test.go into the isolated native source; run `go test -run '^TestMA470FixedCPU$' -count=1 -v` in each source with controlled process order.
