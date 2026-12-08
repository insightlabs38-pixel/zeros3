# LR311: actual delayed joins, no priced policy win

**Verdict: NEGATIVE_WITH_EVIDENCE for this bounded policy, not for all latency-aware caching.** Native [closed DF51 plus MA632](../RECENT_DF51.md) already distinguishes settled page hits and pending joins. The gated signed loopback engine produced one native miss, eight pending demand joins, then one ready hit, all returning exact bytes. One remote GET supplied a 16 KiB native cache page on all eight repetitions. The first harness run had omitted the mandatory local key prefix; the corrected fixture and both logs are retained. No engine code changed.

A deterministic replay used the real public 5,000-event research artifact and four generated controls, same physical allowance, three capacities and three delays. Only residual wait is priced (not assumed TCP/S3 queue overhead), with 16 bytes of candidate metadata per resident page and a paid-LRU ablation to isolate the budget penalty. Not a reproduction of the complete LBU/RFB algorithms. On the real trace:

| Nominal pages / delay intervals | LRU delayed hits → bounded score | Mean wait change | Backend page fills change |
|---|---:|---:|---:|
| 16 / 6 | 598 → 595 | +0.33% | +12 |
| 16 / 20 | 1,261 → 1,195 | −0.41% | +27 |
| 64 / 20 | 1,140 → 1,080 | −1.95% | −22 |
| 256 / 20 | 821 → 821 | +0.12% | +3 |

The 64-page case is −2.05% vs same-capacity paid LRU, below the frozen 10% gate. The unique and one-time burst controls did not improve. At small capacity the shifting-frequency control regressed up to 5.21%, mostly due to the paid slot loss. Report misses, pending waits and ready hits rather than a combined hit ratio. Revisit only with separately authorized and representative demand traces, distinct prefetch accounting, and explicit disk-cache effects; do not change default replacement.
