# MA47: Leaner authority staging with exact proof

**Verdict: EFFECTIVE for scoped allocation work.** Qualified DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, zeros3.go 82955–83642. All changes preserve stored sketch hashes, piece boundaries and physical verification; no authority or planner policy was weakened.

| Independent area | Observed result |
|---|---|
| Small bottom-k | Skipping single-part scheduling and the unnecessary full-list append saved 760 B and 10 allocations on the 4 KiB native case (1,008→248 B/op, 15→5). Exact rolling/sketch receipts match on source archives, window edges and short ReaderAt returns. |
| Bulk ReaderAt rolling | Repeated one-P reads: Lua 6.31→5.04 ms and nginx 36.90→28.14 ms. The corresponding contiguous input is unchanged semantically; large direct-slice wall time was mixed (nginx 28.27→29.11 ms at one P, 20.93→17.17 at three P, overlapping ranges). No general latency claim. |
| Piece plan and output metadata | Coded piece ends used 13,072→11,144 B/op on the fixture with 27 real pieces. Native staged-write reserve: coded 49,984→48,608 B/op, 274→269 allocs; legacy 16,288→15,488 B/op, 118→114 allocs. Not a filesystem throughput result. |
| Exact authority proof | At 4 KiB with seven probes, 410,768→128,144 B/op and 444→438 allocations; main buffer cap and nonshared probe destination reuse were separately scored. Same physical fetch counts, output hashes, short-write and cancellation checks. |
| Typed chronological sorter | 65,536 mixed timestamps 25.36→17.36 ms and two reflection allocations removed. Separate 32,768 distinct-time comparator controls: eager reflection 9.68 ms, gated reflection 7.04 ms, eager typed 7.24 ms, gated typed 5.36 ms. Large unique timings were noisy, not a general migration speed claim. |

The new destination buffers do not introduce caches or skip verification. A cold scan context does not register prefetch/release state here; no context leak was demonstrated. [Scope](SCOPE.md) describes unchanged policy paths.
**Qualification:** 32 exact sketch cases, legacy/coded/opaque cut check, 32 Native proof receipts per tested proof variant, 128,910 ordered candidates, and real post-reopen grouped and loose published-base proofs with the same fetched-byte counts. Selected body, plan, recovery, retention, and grouped lifecycle tests passed, as did targeted race and standalone builds. Diffs were checked against clean DF39; a text apply check also passed at active DF40 ded518d0. Full root suite and real backend benchmarks were not run.

See [method](METHOD.md) and [reproduction](REPRODUCE.md). Unified diffs are against the exact tested source. The reference is an alternative, not something to stack atop its ingredients; no development or Duet branch changes.
