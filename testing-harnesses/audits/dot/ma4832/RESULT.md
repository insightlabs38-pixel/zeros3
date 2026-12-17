# MA4832: bounded SHA passes the real paged read; no default

Two focused normal/race groups, including signed full-descriptor views,
same-/cross-store restore differential, and snapshot deletion witness.
The exact portable frame is still returned in both stock and candidate
when requested. A local descriptor with a deliberately mismatched portable
identity was refused in both arms before a successful show. Stock validation,
page checks, error path, and small/legacy path were preserved.

| 24,000 rows | Median combined allocation MB, A / candidate / B | Median elapsed ms A / candidate / B | Faster than both |
|---|---:|---:|---:|
| Ordinary paged | 82.661 / 75.895 / 82.660 | 73.48 / 83.52 / 67.13 | 0/3 |
| Race paged | 82.728 / 75.965 / 82.732 | 503.77 / 515.48 / 695.93 | 2/3 |
| Ordinary legacy (unchanged) | 73.868 / 73.868 / 73.868 | 82.59 / 65.31 / 72.92 | 2/3 |
| Race legacy (unchanged) | 73.863 / 73.863 / 73.863 | 937.91 / 992.89 / 1378.63 | 1/3 |

The 6.77 MB paged allocation saving carries across ordinary and race.
The unchanged legacy controls also give large apparent timing wins;
this is not a stable speed improvement or a complete restore benchmark.
Keep this prototype for memory-constrained applications, not default.
Separate MA4836 tests sending the canonical validated rows when the frame
already exists; these paths are alternatives, not additive savings.
