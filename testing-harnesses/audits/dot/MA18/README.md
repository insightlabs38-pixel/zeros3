# MA18: online maintenance budgets and local tier planning

DF32 tested source, lines 34161–36142. Seven independent changes selected for developer review. The engine, default policy and persisted format remain unchanged on audit/dot.

| Path | Measured result |
| --- | --- |
| Locator retirement selection | From 1.09 ms to 0.160 ms to identify 128 retirement identities among 4,096 entries; all five alternating pairs faster. Extra scratch ~9.6 KB. Same hide bitmap and retirement flags. A small scan stays in place. |
| Source-byte admission | 4,096 candidates: 2.80 to 0.92 ms. Exact dead-pack handling, stable ties, budget and defer accounting; adds one 128 KB scratch allocation in the measured lane. |
| Recon plan memoization | 4,096 pack identities: 557 to 202 µs and 4,099 to zero allocations; exact existing SHA input stream. The packed data and layout algorithm are untouched. |
| Optimizer due-family projection | At 1,024 pending families: 160 to 116 KB/op, 22 to seven allocations, paired −15.6% in the selected healthy queue. Same ordering, timestamps and reset behavior. |
| Offline tier move planning | A 4,096-pack inventory: 8.61 to 2.64 ms for the selected source tier, with the same file checks and plan. Not a claimed improvement to actual copying or fsync. |
| Online retirement batch scratch | 4,096 harmless scratch paths: 822 to 593 KB/op. Non-group file callbacks and grouped tomb journal order are unchanged. The wall measurement is local-harness only. |
| Remote-collect due path reuse | Local precheck of 256 simulated stub/sidecar pairs: 247 to 214 KB/op. No network operation took place in the benchmark. |

All timings are from controlled in-process fixtures, not end-to-end service or cloud timings. No proof, validation, fsync, cancellation, or unlink barrier is removed. Two small-lane variants were refined before the final measurements; the originals and both datasets remain available. [Methods](METHOD.md) and [reproduce](REPRODUCE.md).
Qualification: 31 affected tests pass on both incumbent and patched engine, one identically skipped; 20 race-enabled runs pass. The cumulative MA17+MA18 stack passes 10 focused checks.

A separate research question is next: whether burst-sensitive optimizer eligibility or maintenance pacing can reduce foreground interference without deferring important work or increasing source debt. The queue allocation improvement alone does not answer it.
