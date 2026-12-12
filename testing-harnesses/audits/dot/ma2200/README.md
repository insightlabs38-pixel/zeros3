# MA2200: Compare exact cold origin plans for the blocked prefetch changes

Interleave stock, skip-fully-covered, lean-table-only, and both. Reset both the local read-index cache and remote page store per arm. Wait for outstanding prefetch before reading the origin counters. All 336 signed responses were exact; all 84 trials emitted exactly the same ordered object-key and physical byte intervals as stock (checked per lane).

| Requests | Plan intervals per trial | Origin GETs | Origin bytes |
|---|---:|---:|---:|
| Whole | 126 | 3 | 1,638,400 |
| 4 KiB | 5 | 3 | 81,920 |
| 607 KiB | 49 | 6–7 | 966,656 |

GET grouping for the wide lane varied in stock and the alternatives, but total origin bytes and the input plan did not change. Skip-only paired wall medians 0.996 / 0.913 / 0.976× (whole/4 KiB/wide); timings mixed. The combined variant had 1.112× median wide time. Keep only the independently qualified MA2198 version; retain the lean implementation as a research experiment.
