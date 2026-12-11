# MA1244: explicit foreground reserve recovers tails in the first screen

**Outcome: test a same-pack holdout; no rollout.** Compare stock (0), actual-size charge only (1), and actual-size charge plus one (2) or two (3) reserved origin slots. The reserve is a diagnostic gating known local background URLs before the existing eight-slot origin semaphore. Under this fixture, actual-size charge again reduced GETs but worsened narrow-read tails; the reserve kept the GET reduction and improved those tails. Five interleaved four-arm groups per lane, 2,100 full scans and 1,280 exact signed foreground replies. Every enabled gate was exercised and had no remaining permits.

| 3 ms delay | Stock | Actual charge | +1 reserve | +2 reserve |
|---|---:|---:|---:|---:|
| Mixed median foreground p95 | 22.0 ms | 35.3 ms | 15.2 ms | 15.7 ms |
| Mixed paired foreground p95 ratio vs stock | — | 1.766× | 0.601× | 0.677× |
| Mixed median scan finish | 59.4 ms | 45.6 ms | 51.9 ms | 54.8 ms |
| Mixed median GETs | 108 | 85 | 85 | 85 |
| Scan-only median finish | 53.1 ms | 42.8 ms | 47.9 ms | 49.1 ms |
| Scan-only median GETs | 62 | 38 | 38 | 38 |

Two reserved slots improved delayed mixed foreground p95 in all five pairs, but cost median scan time against charge-only; one slot was faster on median but missed one peer pair. The 0 ms lane also improved peer p95 in four of five pairs for either reserve, with noisy timing. Origin readback remained exact; mixed prefetch may partition the same workload differently. These are loopback timings with a known scan URL set, not a measured multi-tenant production QoS result. A real foreground read can share the very URL a scan is reading; a new proof must tag the reader path and cover that overlap before discussing an engine patch.
