| Lane | Scenario | Path | Roots / cohort lookups | Packs / held / pending | Allocation MB | CPU ms | Wall ms | Wins alloc/CPU/wall |
|---|---|---|---:|---:|---:|---:|---:|---:|
| owner-focus | online-hold | stock | 512 / 512 | 3 / 2 / 21 | 1.840 | 3.618 | 2.436 | - |
| owner-focus | online-hold | nonnull no-op | 512 / 0 | 3 / 2 / 21 | 1.760 | 3.140 | 2.054 | 5/3/4 |
| owner-focus | online-hold | nil | 0 / 0 | 3 / 2 / 21 | 1.681 | 3.150 | 2.058 | 5/3/4 |
| owner-focus | online-hold-no-cap | stock | 512 / 512 | 22 / 4 / 0 | 1.854 | 3.755 | 2.462 | - |
| owner-focus | online-hold-no-cap | nonnull no-op | 512 / 0 | 22 / 4 / 0 | 1.773 | 3.675 | 2.262 | 5/2/5 |
| owner-focus | online-hold-no-cap | nil | 0 / 0 | 22 / 4 / 0 | 1.695 | 3.659 | 2.245 | 5/3/4 |
| owner-focus | online-disabled | stock | 512 / 512 | 26 / 0 / 0 | 1.860 | 3.942 | 2.561 | - |
| owner-focus | online-disabled | nonnull no-op | 512 / 512 | 26 / 0 / 0 | 1.859 | 3.944 | 2.607 | 1/2/2 |
| owner-focus | online-disabled | nil | 512 / 512 | 26 / 0 / 0 | 1.851 | 3.888 | 2.485 | 2/2/2 |
| owner-focus | offline-cohorts | stock | 512 / 512 | 26 / 0 / 0 | 1.855 | 3.927 | 2.554 | - |
| owner-focus | offline-cohorts | nonnull no-op | 512 / 512 | 26 / 0 / 0 | 1.852 | 3.791 | 2.511 | 3/3/3 |
| owner-focus | offline-cohorts | nil | 512 / 512 | 26 / 0 / 0 | 1.859 | 3.843 | 2.423 | 1/2/2 |
| owner-focus | offline-ignore-control | stock | 512 / 512 | 26 / 0 / 0 | 1.832 | 3.853 | 2.494 | - |
| owner-focus | offline-ignore-control | nonnull no-op | 512 / 0 | 26 / 0 / 0 | 1.774 | 3.634 | 2.258 | 5/4/4 |
| owner-focus | offline-ignore-control | nil | 0 / 0 | 26 / 0 / 0 | 1.696 | 3.581 | 2.213 | 5/4/4 |
| owner-race | online-hold | stock | 512 / 512 | 3 / 2 / 21 | 1.900 | 18.950 | 14.691 | - |
| owner-race | online-hold | nonnull no-op | 512 / 0 | 3 / 2 / 21 | 1.785 | 15.925 | 11.840 | 5/4/4 |
| owner-race | online-hold | nil | 0 / 0 | 3 / 2 / 21 | 1.715 | 15.938 | 11.702 | 5/4/5 |
| owner-race | online-hold-no-cap | stock | 512 / 512 | 22 / 4 / 0 | 1.908 | 16.541 | 12.620 | - |
| owner-race | online-hold-no-cap | nonnull no-op | 512 / 0 | 22 / 4 / 0 | 1.797 | 14.744 | 10.921 | 5/3/4 |
| owner-race | online-hold-no-cap | nil | 0 / 0 | 22 / 4 / 0 | 1.719 | 14.048 | 10.175 | 5/5/5 |
| owner-race | online-disabled | stock | 512 / 512 | 26 / 0 / 0 | 1.911 | 16.994 | 13.148 | - |
| owner-race | online-disabled | nonnull no-op | 512 / 512 | 26 / 0 / 0 | 1.913 | 16.746 | 12.840 | 1/2/1 |
| owner-race | online-disabled | nil | 512 / 512 | 26 / 0 / 0 | 1.915 | 17.375 | 13.323 | 0/0/0 |
| owner-race | offline-cohorts | stock | 512 / 512 | 26 / 0 / 0 | 1.914 | 19.210 | 14.661 | - |
| owner-race | offline-cohorts | nonnull no-op | 512 / 512 | 26 / 0 / 0 | 1.907 | 18.893 | 14.678 | 3/1/1 |
| owner-race | offline-cohorts | nil | 512 / 512 | 26 / 0 / 0 | 1.915 | 19.430 | 14.867 | 1/2/2 |
| owner-race | offline-ignore-control | stock | 512 / 512 | 26 / 0 / 0 | 1.887 | 21.727 | 15.854 | - |
| owner-race | offline-ignore-control | nonnull no-op | 512 / 0 | 26 / 0 / 0 | 1.790 | 19.845 | 14.168 | 5/3/3 |
| owner-race | offline-ignore-control | nil | 0 / 0 | 26 / 0 / 0 | 1.720 | 16.419 | 11.909 | 5/4/4 |
