# MA43: remove xdelta residual and dictionary trial work

**Verdict: EFFECTIVE in tested xdelta encode paths.** Closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`, lines 78350–80003. [Method](METHOD.md) · [Reproduce](REPRODUCE.md). This is a wire-identical optimization audit, not an alternative compression format or storage ratio result.

| Lever | Matched evidence |
|---|---|
| Honor disabled demotion before building its candidate | The warmed disabled-demotion envelopes use 298,704→262,608 B/op on real ZeroS3 history and 1.32→1.12 MB/op on Lua. This is the controlled disabled option, not a claim that the default is disabled. |
| Skip allocation if there is nothing to demote; reserve once if there is | Isolated zero-detour frame tape: 97,904 B/op and 10 allocations → zero, with the same nil result. Synthetic true-detour tape: 97,904→40,960 B/op. Real engine tape with a candidate uses fewer allocations (8→1) but slightly more B/op (24,176→24,576). |
| Reuse a writer **only for the same dictionary** | On the initial real dictionary screen, the isolated change cuts Lua B/op by about 32% and ZeroS3 history by about 37%. Under warm-pool controls the non-window composition still cuts Lua 63.95→42.94 MB/op and engine 53.70→32.89 MB/op. |
| Allocate dictionary bytes once and drop grams that crossed the frequency cap | Exact independent ablations; smaller or noisy effects. Do not transfer the writer’s large savings to these two changes. |
| Count dictionary windows directly and roll the ordered sums | On real engine history, in the contiguous-window profile, warm allocs/op drop 32,876→14,088 and local elapsed about 32%. Lua allocs drop 21,219→10,963 but timing is workload-dependent. Tie order and both original start alignments are checked by a separate 500-case oracle. |

**Selected composition:** In the separate final warm paired run, real engine history used 53.70→31.56 MB/op and Lua 63.95→42.29 MB/op in dictionary mode, with unchanged envelopes. Local median elapsed ratios were 0.61 and 0.74, respectively. The Lua window branch had a slower individual pairing, so do not generalize the elapsed result.

**Qualification:** Six core ablations and both window variants matched all 20 complete stock envelopes; later two-base holdout matched each of its five envelope hashes. Dictionary and residual modes were selected on the known controls. The final patch passed the ordered-window oracle, targeted race, archive version-3 signed reads (24 operations), native residual lifecycle and reclaim, existing feature and version-4 roundtrip controls, and standalone build. The first new signed harness failure is preserved; the successful harness identifies an actually published native xdelta before serving it.

**Recommendation:** Prefer the selected byte-identical patch as an integration candidate for actual xdelta encoder configurations, with a fresh benchmark on the live closed branch. No end-to-end throughput, production p95, space saving, or format-change claim. Preserve standalone forks so a developer can choose only the low-risk parts.
