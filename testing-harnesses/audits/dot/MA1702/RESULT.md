# MA1702 | Blocked history holds on distinct normal-GC stores

Pinned DF77/78 with the MA1697 portfolio in both arms. Hold out two native 1,920-current-root layouts under normal Go GC: even 5,760 historical versions, and skewed 3,867 historical versions plus 640 snapshot references. Compare legacy history enumeration to the block-staged helper, preserving exact order and every verification. All 32 reports and 64 independently signed survivor responses match.

| Layout | Process allocated bytes, legacy → staged | CPU median | Warm wall median |
|---|---:|---:|---:|
| Even | 16,062,864 → 13,843,960 | 30.42 → 25.57 ms | 19.87 → 17.43 ms |
| Skewed + snapshot | 12,853,456 → 11,052,148 | 23.53 → 23.76 ms | 15.62 → 15.69 ms |

Both allocate about 14% less. The skewed holdout's time is essentially flat; do not generalize the even timing. This supports the large-history path, not unconditional 512-row staging for tiny histories. Exact clean history-heavy patch is MA1701 and the small-history check is MA1703.
