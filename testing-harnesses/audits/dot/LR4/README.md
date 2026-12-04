# LR4: cheap descriptor-cache hits versus scan and workload shifts

**Verdict: LIMITED. Keep stock LRU as the default.** SIEVE survives scans and skew better in controlled native trials, but its extra opens and latency on phase changes fail the frozen adoption gate. FIFO is a useful hit-path control, not a recommendation. Q1 tested source `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`.

Five full texts spanning 2024–2026 (three from 2026), plus a separately marked abstract and official implementation documentation. [Source ledger](SOURCES.md) separates author claims, transferred mechanisms and limitations. In particular, an open-file slot is not a byte-counted object. S4-FIFO's online-selection idea is relevant, but here the evidence does not justify importing an adaptive control plane yet.

## Native results at 32 cached descriptors

| Trace | Serial LRU opens | Serial SIEVE opens | Serial FIFO opens | SIEVE paired concurrent time vs LRU |
| --- | ---: | ---: | ---: | ---: |
| Stable hot set | 12 | 12 | 12 | -17%, noisy; FIFO -19% on same all-hit lane |
| Zipfian | 11,139 | 8,426 | 13,174 | -17%, all five paired runs faster |
| Alternating scans | 13,568 | 12,308 | 13,568 | -15% median, noisy |
| Eight changing cohorts | 4,443 | 5,227 | 8,274 | +16% median, noisy |
| Sliding recency | 1,650 | 1,703 | 1,650 | +10%, every pair slower |

Serial traces include 32,768 identical reads per policy and compare actual file bytes. All 45 cases (five workloads, three capacities, three policies) are reproducible. SIEVE on the 32-slot skew lane took serial misses from 33.99% to 25.71%; on the cohort-shift lane it raised 13.56% to 15.95%. At 16 slots it was more favorable on that cohort trace, so the result is not even monotonic with the FD budget. Concurrent opens/op is not a miss ratio: it includes duplicate concurrent calls to open the same path. Timings are from local warm files, not storage latency or HTTP throughput.

The audit-only patch retains the native mutex/map, leases, dequeue/close order, explicit evictions, and temporary capacity overshoot while descriptors have readers. It only changes promotion/selection and adds a policy field for matched controls. LRU shares the experimental switch in the timing binary, but keeps its original replacement rule. All policies passed held-descriptor/readback tests, and stock concurrent, signed retirement, and seal/move tests. The separate original exact-LRU unit test ran with policy LRU only. Shadow evaluation or a workload classifier might be worthwhile after collecting real replayable per-pack traces, but not an immediate replacement. MA6's already-front relink skip is independent and preserves LRU.

## Reproduce

Apply `patches/policies.patch` to the immutable pin in a detached checkout and copy `code/lr4_probe_test.go` into the root. Build with `GOMAXPROCS=4 go test -c -o /tmp/lr4.test`, then `bash code/run.sh /tmp/lr4.test <out>` from the checkout. Summarize via `python3 code/summary.py <out>`. The override `ZEROS3_LR4_FD_POLICY` exists only in the analysis patch, never on the live development branch. A focused -race build also passed the concurrent held-descriptor test across all three policies; no full race or root suite was run. No optimizer or pack storage formats were changed.
