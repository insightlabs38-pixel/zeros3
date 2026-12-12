# MA2103: real stores confirm the idle compiled-cache tax

Reopen twelve real stores that have a bucket but no delta requests,
hold the handles, and measure Go HeapAlloc after forced GC. Seven
rotations compare stock, first-use lazy full rings, and incremental
histories; both candidates have identical idle behavior.

| Metric, all 12 stores | Stock | Lazy | Progressive |
|---|---:|---:|---:|
| Additional live heap, bytes | 2,988,864 | 629,552 | 629,552 |
| Allocated bytes | 3,273,744 | 913,248 | 913,248 |
| Median elapsed open, ms | 2.216 | 1.207 | 1.152 |

Live-heap savings are 192 KiB per opened store. Timing is specific
to these small stores; this is not a loaded-store startup guarantee.
A separate direct authority-reader diagnostic
opened a real released nginx archive stored as an authority pin.
All six exact ranges passed, and only one sequential-scan key was
touched: pin reads do not populate the compiled-program ghost list.
