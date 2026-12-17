# MA4698 complete: binary live set avoids offload's hex-map round trip

In DF121/122, the full reachability observer, owner labels, physical
pack selection, groups, offsets and true signed remote writes were
unchanged. Reopened exact reads and deep verification passed in both
modes. The test-only twin passes existing binary liveness into pack
usage instead of converting it to two string maps and decoding it again.

Ordinary medians over three complete plans per measurement:

| Real fixture | Allocations, A / binary / A2 | Wall, A / binary / A2 |
| --- | --- | --- |
| No added hot roots, cohorts used | 0.599 / 0.428 / 0.599 MB | 0.73 / 0.64 / 0.75 ms |
| 1,024 added hot roots, cohorts used | 8.757 / 6.249 / 8.759 MB | 11.39 / 9.79 / 10.83 ms |
| 1,024 added hot roots, ignore cohorts | 8.760 / 6.237 / 8.752 MB | 11.01 / 11.54 / 11.33 ms |

Race allocations fell similarly in every fixture. Approximately 29%
less allocation persisted at real-path scope; timing did not improve
uniformly. [MA4708](../ma4708/PLAN.md) checks a clean patch, cold
inline-manifest residency, and authority/online controls before promotion.
