# MA1247: protect a signed foreground read of the very pack being scanned

**Outcome: test a work-conserving reserve before proposing a product patch.** Unlike MA1244, the gate recognizes internal scan contexts, not a list of different URLs. Include a verified whole scan of the physical pack supplying the signed foreground ranges. In every reserve arm the exact same origin URL saw both gated scan and ungated foreground traffic; no leaked permit, 1,440 exact full scans and 1,280 exact signed range replies across the two delay lanes.

| Delay | Metric | Stock | Actual charge | +1 slot | +2 slots |
|---|---|---:|---:|---:|---:|
| 3 ms | Median run foreground p95 | 20.8 ms | 45.4 ms | 16.2 ms | 18.5 ms |
| 3 ms | Median scan finish | 63.7 ms | 58.0 ms | 56.4 ms | 62.5 ms |
| 12 ms | Median run foreground p95 | 65.2 ms | 57.7 ms | 32.0 ms | 28.2 ms |
| 12 ms | Median scan finish | 148.7 ms | 100.4 ms | 145.7 ms | 145.3 ms |

Two-slot p95 was 0.434× paired median at 12 ms and improved all five pairs, with GETs still around 86 rather than 112 and peak live slabs 47 rather than 64 MiB. It gave back most of charge-only's scan elapsed benefit at that delay. One slot was better in the 3 ms median and missed one mixed foreground pair in each lane. No broadly preferred fixed reserve or production SLA follows. The same-key proof establishes the classification works on these scan and signed foreground paths, not on every maintenance path. Preserve the test code without changing default admission or remote format.
