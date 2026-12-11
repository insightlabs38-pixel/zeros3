# LR553 | Cross-class sharing and catalog churn challenge epoch placement

On the stock LR552 fixture, replace the first 512 KiB of a fixed catalog item with byte-identical old-release data (cross-role CAS sharing), or explicitly overwrite one catalog item late in the history (a role whose expected lifetime changed). Compare mixed period and epoch-separated layouts to the same native retention/repack. All 496 signed parts and every resulting pack verify.

| Cohort / prior release retained | Replacement writes, mixed → epoch | Allocated pack bytes reclaimed, mixed → epoch |
|---|---:|---:|
| Old-release bytes also live in catalog / 0 | 4,349,814 → 667,378 | 2,789,376 → 2,781,184 |
| Old-release bytes also live in catalog / 1 | 2,245,942 → 667,378 | 1,126,400 → 1,126,400 |
| Fixed catalog later overwrites / 0 | 2,246,214 → 6,453,822 | 5,414,912 → 5,431,296 |
| Fixed catalog later overwrites / 1 | 2,245,766 → 142,342 | 1,650,688 → 1,650,688 |

Cross-class sharing reduces the write benefit from LR552's cleaner panel but does not eliminate it. A wrong stability assumption can invert the result: epoch sealing with all catalog objects together nearly triples writes after full historical expiry on the churn panel. Manifest single-record trace read count and bytes matched, but it does not cover all body-run I/O. LR554 prices per-family boundaries and body-file reads separately. No automatic class policy or format change.
