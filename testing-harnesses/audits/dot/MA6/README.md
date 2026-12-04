# MA6: native codec, exact parse and pack descriptor hot paths

**Verdict: EFFECTIVE for match scratch allocation. Other wins are workload-limited.** Source: Q1 tested `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`, close `07639e8`. DF32 `2d349bc` is active and not a benchmark baseline. Patches only; no changes to engine code or format on this branch.

| Finding | Measured result | Decision |
| --- | --- | --- |
| MA6-001: keep the reusable LZRC match scratch base | Native 64 KiB source encode: **8,827 allocations and 213,825 B/op → zero**, and the prior-dictionary lane **8,115 and 226,674 B/op → zero**. Baseline profile attributes 97.38% of allocated objects to `lzrcEncoder.find`; after the patch that site disappeared from the top allocation profile. Paired source time -11% with a large outlier; dict time -2% with overlap. | Strongest patch. The rejected short-match prefix used to advance the reusable slice base; the caller still sees exactly the same trimmed matches in the same order. Treat CPU effect as inconclusive. |
| MA6-002: speed long overlapping native LZRC copies | Period-1/5 controls -83%/-54%; authentic source decode -2.5% with overlap; authentic preceding-dictionary lane -7.1% paired, all five pairs faster. | Independent candidate for repeat-rich reads; do not add to MA5's DEFLATE gains or claim signed GET throughput. |
| MA6-003: skip unreachable price work at the parse horizon | Period-1/5 native encode -15%/-9%; authentic source and preceding-dictionary timing neutral to worse and noisy. Encoded bytes unchanged. | Hold, rather than promoting a narrow synthetic win. |
| MA6-004: price all slot-tree leaves once | Exact bytes and allocations; no stable CPU gain on source, dictionary or short-period encoder lanes. | No benefit at measured encoder boundary. |
| MA6-005: avoid relinking descriptor already first | Concurrent warmed one-file acquire/read/release -18% paired. Eight and 32 files were neutral or noisy. No change to opens or selection in the tested warm set. | Keep narrow, exact LRU alternative. LR4 will test whether changing eviction policy helps when contention coexists with scans. |

## Audit map and gates

- **10067–10299**, inflate: separate exact bit/length validation and dynamic-tree build from host timing. MA5's short-repeat change belongs to the adjacent helper; no additional parser change here.
- **10300–11319**, LZRC state/decode and encoder parse: reviewed probability initialization (already a template), distance/match copy, per-block dictionary state, match candidate and price lifetimes. Five isolated patches retained including counterexamples. Encoder scratch is reused synchronously; filtered views are not retained after the current parse step.
- **11320–11887**, emission and coalesced reads: byte-exact test receipts, descriptor ownership and cache lock/retirement contracts, bounded buffers. The descriptor patch skips only an idempotent list mutation, not lease refcounts or checks. No change to I/O grouping.
- **11888–12018**, compressor selection: standalone DEFLATE fallback, strict size thresholds, reuse and dictionary scope unchanged. No storage-byte difference was measured or expected for byte-exact paths.

Five alternating pairs per lane; Go 1.27.0 and 4 Go processors. Authentic source and prior-source-dictionary panels plus generated periodic controls. Twenty-four encoded output hashes matched baseline on every isolated variant, and every test stream decoded exactly. 30 focused top-level passes across baseline and five candidates, including native block independence, parallel decode, FD cache unit/concurrency, and independent patch reapplication matching tested engine bytes. No full suite, race, RSS or signed HTTP timing claimed. [Raw stats](raw/summary.tsv), [baseline allocation profile](raw/profile-base.log), [patched profile](raw/profile-matches.log).

Run `bash code/run.sh <repo> <go-1.27.0> <empty-scratch>` to rerun the exactness and alternating A/B tests. The profile control used `-test.bench '^BenchmarkMA6Encode$/^source$' -test.benchtime=10x -test.memprofilerate=1 -test.memprofile <file>`; the allocation profile is attribution evidence, not a timing run.
