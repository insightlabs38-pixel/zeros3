# MA1238: scan-window savings did not protect foreground tails

**Outcome: hold the actual-charge policy. Treat the sized-only patch as a memory candidate, not a production default.** On pinned DF69/70, 35 physical pack scanners (22 short, 10 medium, 3 wide) competed with four workers issuing signed 4 KiB reads of the pinned SQLite archive. 630 full scans and 576 exact foreground responses across 18 fixture runs; every scan matched its pre-offload SHA. Both variants used the normal shared remote request cap. The delayed arm adds 3 ms before loopback range dispatch; these are local experiments, not remote-production latency estimates.

| Delay | Metric | Stock | Sized only | Sized + actual charge |
|---|---|---:|---:|---:|
| None | Median peak leased buffers | 64 MiB | 25 MiB | 43 MiB |
| None | Median GETs | 109 | 107 | 84 |
| None | Median foreground run p95 | 17.0 ms | 15.1 ms | 29.9 ms |
| 3 ms | Median peak leased buffers | 64 MiB | 22 MiB | 43 MiB |
| 3 ms | Median GETs | 109 | 108 | 85 |
| 3 ms | Median foreground run p95 | 21.2 ms | 24.0 ms | 33.0 ms |

In each delay lane, actual charging reduced GETs in all three pairs, with origin bytes changing at most about 0.14% per pair and no output changes. The delayed actual-charge foreground p95 was worse in all three paired runs (1.35–5.04×); the observation includes one unusually slow trial and is a screening signal, not a production regression estimate. Sized-only reduced live buffer capacity in all six pairs and retained the stock charge, but its delayed foreground p95 also worsened in all three (1.09–2.71×). Peak payload slab capacity is not process RSS or idle pool residency. Repeat with stock A/A variance, the exact clean MA1236 source and a foreground-reserve variant before making any rollout decision.
