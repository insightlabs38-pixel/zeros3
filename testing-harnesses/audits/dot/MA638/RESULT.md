# MA638: physical reconciliation becomes material under budget pressure

Instrumented the existing remote disk-cache path over exact MA632. No on-disk or policy change. Sparse distinct 16 KiB native pages were written and read back under checked owned scratch stores; 24 exact arms, 9,216 timed puts with immediate exact readbacks. For pressure, the native cache was initialized generously, reconciled, then constrained to physical bytes plus four filesystem blocks; reservation, low-disk guard, eviction and after-write proof remain real. No production cache footprint or timing is inferred.

| Shape | Physically scanned files across 384 puts | Counter interpretation | Median scan share of put time CPU0 / CPU8 |
|---|---:|---|---:|
| below budget, either 48 or 768 starting files | 0 | no pressure scans or evictions | 0 / 0% |
| 48 files under pressure | 3,773 across 77 scans | 385 files evicted; 0 unsettled entries at visit | 17.0 / 14.7% |
| 768 files under pressure | 3,845 across 5 scans | 385 evicted; 0 unsettled entries at visit | 28.2 / 29.7% |

Large-pressure individual shares ranged 7–38%; the smallest share coincided with a slow put block and is retained. OS allocation observations and races with other operations may differ in a live store. A zero dirty count is not proof of physical permanence; do not omit the stat scan or bypass the free-space check. MA639 instead keeps the exact same syscall for the closed-handle branch and tests avoiding an unnecessary Go FileInfo allocation.
