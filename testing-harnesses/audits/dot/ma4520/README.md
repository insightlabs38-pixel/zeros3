# MA4520: bounded recipe trees retain the win across two signed packed files
Publish only existing concat roots in isolated pristine test stores, preserving ordinary CDC. For each flat or 256-member tree arm, reopen, alternate 32 exact signed 64-byte ranges across two actual 617-field public Vortex files, and repeat. Every range uses the native reader with no fallback; deep verification passes. The counter reports verified raw recipe chunk bytes through the actual store source, not physical device bytes or latency.

| Cache budget | Flat first / repeated | Tree first / repeated |
|---|---:|---:|
| 1 MiB | 8,021,376 / 8,021,376 | 210,792 / 0 |
| 16 MiB | 501,336 / 0 | 210,792 / 0 |

At 1 MiB, 128 verified recipe-component fetches per flat pass become 26 initially and zero on repetition. Normal and race counters match. This holds for the demonstrated alternating workload, not arbitrary concurrency or other cache contents; the body bytes and occupied store still include original CDC. No production writer, format or default change.
