# MA4326: record gaps, not missing pack primaries

Exact pack locator geometry from the pinned MA4318 holdout inputs
and identical archive/shuffle ingest order. Every first-page row
has an eligible hot sealed primary. Yet a 256-byte gap cap finds
no four-record run. Actual adjacent extents within each 64-row
window are widely spaced.

| Archive-order root | Median actual gap | p95 gap | Batching modeled at 1 KiB gap | At 4 KiB gap |
|---|---:|---:|---:|---:|
| curl | 1,621 B | 15,704 B | 106 / 512 rows, +70,464 B | 112, +130,339 B |
| nginx | 8,485 B | 120,083 B | 6 / 500 rows, +2,945 B | 91, +130,989 B |

At 4 KiB the nginx candidate spends ~14 extra stored bytes for
each useful stored byte covered. Shuffled curl has no group even
at 16 KiB; shuffled nginx root reaches just 12 of 500 at 16 KiB.
The fixed total surplus ceiling also makes wider gaps nonmonotone:
archive-order curl falls from 112 to 33 rows at 16 KiB as early
costly runs consume the budget. All 48 locator/sweep rows exactly
match ordinary/race. Widening is not a recommendation. Calls and
overread in this census are modeled on actual offsets, not measured
device reads; MA4318 remains the signed evidence for the current cap.
