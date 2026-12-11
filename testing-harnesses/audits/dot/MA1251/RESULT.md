# MA1251: lend idle origin slots back to the background scanner

**Outcome: retain the work-conserving arbiter for a real-maintenance holdout, no default.** Repeat the same-pack signed lane, adding an arbiter that lets background fill unused slots unless foreground is actually waiting. It does not preempt admitted requests. Five crossed groups over five arms and three workloads, 2,700 full physical pack scans and 1,600 exact signed foreground replies. Both request classes reached the same origin object in reserved arms, and all gates drained.

| Local origin control | Stock | Actual charge only | Static two slots | Lend idle slots |
|---|---:|---:|---:|---:|
| 3 ms mixed, median foreground p95 | 31.2 ms | 32.7 ms | 12.6 ms | 18.7 ms |
| 3 ms mixed, median scan finish | 64.6 ms | 49.7 ms | 58.5 ms | 52.8 ms |
| 12 ms mixed, median foreground p95 | 66.4 ms | 73.3 ms | 29.4 ms | 38.8 ms |
| 12 ms mixed, median scan finish | 163.1 ms | 95.8 ms | 145.3 ms | 123.5 ms |
| 12 ms scan-only median finish | 130.6 ms | 91.3 ms | 111.4 ms | 86.5 ms |

The dynamic arm improved mixed p95 and scan completion in all five pairs vs stock in both delays, but protected tails less than keeping two slots empty. At 12 ms, its paired p95 median was 0.590× stock and its paired scan finish 0.778×. For background alone it did about the same as charge-only and still used a median 39 GETs. There were host timing outliers, the origin is synthetic loopback, and the tested traffic is not a production starvation or scheduling proof. Keep unchanged charge/sizing, actual charging and request policy as separate switches in any native holdout.
