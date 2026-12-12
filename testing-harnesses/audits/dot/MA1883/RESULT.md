# MA1883: Verify foreground scheduler effects persist at four runtime processors

Reused MA1879's fixed three Verify starts and absolute-arrival signed
read harness. Four rotated pairs per layout and runtime condition,
7,168 exact range responses and 96 matching Verify reports.

| Condition | Layout | Verify work ms | Service p95 ms | Scheduled p95 ms |
|---|---|---:|---:|---:|
| Four P, GC 72 | Raw 64 KiB | 188→83 | 1.41→0.49 | 2.88→6.26 |
| Four P, GC 72 | DEFLATE 64 KiB | 233→147 | 2.06→1.20 | 3.08→13.59 |
| Two P, GOGC=off | Raw 64 KiB | 147→123 | 0.21→0.22 | 12.14→10.61 |
| Two P, GOGC=off | DEFLATE 64 KiB | 255→223 | 0.39→0.40 | 15.68→15.81 |

Medians of per-process measurements. With ordinary GC at four P the
service time gain and release-lag penalty both remained. When GC was
disabled for this short process, stock acquired a release-lag profile
similar to the allocation-saving candidate. This makes collector-related
scheduling a useful explanation to test, not proof of a particular
preemption mechanism. Disabling GC is not an operational recommendation.
