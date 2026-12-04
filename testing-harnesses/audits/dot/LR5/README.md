# LR5: recent LZ77 search and random-access geometry

**NEGATIVE_WITH_EVIDENCE for changing the native LZRC search; EFFECTIVE as a geometry measurement.** No defaults changed. [Six full-text primary sources](SOURCES.md), five from 2026, led to two independent experiments. The tested pin is Q1's `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`. DF32 was still in qualification at review (923d85a); the observed development diff touched late optimize paths, not this matcher. Duet F18's independent 64 KiB root control and DF23's native codec sweep are complementary, not comparisons against these builds.

## 1. Can a longer seed make a shorter chain practical?
The common control is native depth 16 plus MA6's exact buffer fix. Holding its existing wire, decoder, price DAG and history constant, compare depth 8 only versus one new six-byte fallback at depths 8 and 16. This borrows WZIP's split search idea, not its length-dependent format. See [frozen gate](FROZEN.md).

| Candidate | Paired native encode and encoded size evidence | Outcome |
|---|---|---|
| Depth 8 only | Primed ELF −11.9% time, +0.629% frames. Primed HTTP source +1.765% frames. | Fails maximum size regression. |
| Depth 8 + long seed | Primed HTTP source −26.0% time (all five −28.4%…−9.3%), +0.833% frames; it recovered 188 B of depth-only's 356 B penalty. Primed ELF −12.3% median but overlap (+11.7% max). SST +13.6% median with wide range. | Fails time/no-harm gate. Two extra index tables add 128 KiB retained per encoder. |
| Depth 16 + long seed | Primed timezone zip −1.230% frames, +19.7% median time; SST +25.7% median time. Elsewhere most size savings below 0.5%. | Fails general improvement gate. |

All 56 encoded corpus/mode lanes decoded exactly, plus two existing DF29 tests per build (block/model lifetime and parallel decode). Source digests and rerun patch source matched. Initial harness preflight passed a nil range model to the low-level decoder; corrected the caller to pass fresh reset state before the real run, without changing criteria, inputs or engine. No full suite, signed ingest or production store latency/ratio claim. Timings exclude initial dictionary priming but include first-use writer and buffer growth amortized over each run. Bench samples are small, use five interleaved repetitions on a single EPYC 9V74, and are noisier than deterministic byte counts. Raw fallback and illustrative same-size framing are counted; the primed lane doesn't price the dictionary as a deployed format.
A separate CPU profile of the same-prefix and primed ELF lanes attributed 43.0% of sampled CPU to the baseline finder (cumulative), versus 33.8% on depth 8 plus seed. This supports the search-cost mechanism, not a universal speedup; the sample mix and exercised iterations differ.

## 2. How much archive growth buys a 16 KiB p95 input-byte budget?
In the [geometry control](GEOMETRY.md), tested 4, 16, 64, 256 KiB and whole-file DEFLATE units with an actual 64-byte SHA-backed index record per frame. Checked all 10,240 returned 4 KiB ranges exactly. Every uniform or aligned holdout at 64 KiB exceeded the budget. Uniform access selected 4 KiB for ELF/SST and 16 KiB for Go HTTP/timezone, costing **8.7%, 20.0%, 11.6%, and 22.6%** more than 64 KiB for SST, ELF, HTTP, and timezone respectively. Aligned accesses selected 16 KiB for every family. This is selected stored bytes plus index/header, not physical disk pages, network fetches or observed latency. One size is not universal; the per-family choice is an oracle rather than a candidate selector. DF23 remains the stronger integrated baseline.

## Handoff and reproduction
- Keep native depth 16. If measurements at the cold-transition or repack caller warrant another test, instrument chain exhaustion first on authentic held-out objects. Selectively pay the extra hash only if an inexpensive source predicate predicts a costly chain; cap per-worker table memory.
- A more valuable follow-up than another fixed-depth test is to price independent roots or frame geometry under real authenticated range traces. Compare native DF23 64 KiB and 16 KiB against a fixed-byte-budget adaptive choice, charge index/verification/GET count and retained dict bytes, and only then compare signed latency.
- [Code](code/) · [Exact diffs](patches/) · [Raw native](raw/summary.tsv) · [Raw geometry](raw/geometry.tsv). Run `bash code/run.sh REPO /path/to/go FRESH_SCRATCH` with Go 1.27.0 and Python 3.11+.
