# MA4890: paired signed measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---|
| owner-focus | 40 | buffered controls | 1 | 26,010 | 0.438 | 0.796 | 0.664 | controls |
| owner-focus | 40 | direct envelope | 1 | 26,010 | 0.444 | 0.784 | 0.669 | 0/4 / 2/4 / 1/4 |
| owner-focus | 40 | coalesced envelope | 1 | 26,010 | 0.441 | 0.745 | 0.664 | 1/4 / 2/4 / 2/4 |
| owner-focus | 320 | buffered controls | 1 | 207,308 | 3.317 | 5.627 | 4.229 | controls |
| owner-focus | 320 | direct envelope | 962 | 207,308 | 2.057 | 4.951 | 3.576 | 4/4 / 4/4 / 4/4 |
| owner-focus | 320 | coalesced envelope | 7 | 207,308 | 2.205 | 4.276 | 3.267 | 4/4 / 4/4 / 4/4 |
| owner-focus | 768 | buffered controls | 1 | 498,114 | 8.253 | 13.730 | 10.273 | controls |
| owner-focus | 768 | direct envelope | 2,306 | 498,114 | 4.833 | 14.493 | 10.038 | 4/4 / 2/4 / 2/4 |
| owner-focus | 768 | coalesced envelope | 16 | 498,114 | 5.036 | 11.248 | 8.123 | 4/4 / 4/4 / 4/4 |
| owner-race | 40 | buffered controls | 1 | 26,010 | 0.496 | 5.494 | 4.946 | controls |
| owner-race | 40 | direct envelope | 1 | 26,010 | 0.499 | 5.311 | 4.925 | 1/4 / 1/4 / 1/4 |
| owner-race | 40 | coalesced envelope | 1 | 26,010 | 0.490 | 5.091 | 4.689 | 0/4 / 3/4 / 2/4 |
| owner-race | 320 | buffered controls | 1 | 207,308 | 3.529 | 37.124 | 34.006 | controls |
| owner-race | 320 | direct envelope | 962 | 207,308 | 2.428 | 35.370 | 27.514 | 4/4 / 2/4 / 3/4 |
| owner-race | 320 | coalesced envelope | 7 | 207,308 | 2.467 | 31.509 | 26.415 | 4/4 / 2/4 / 3/4 |
| owner-race | 768 | buffered controls | 1 | 498,114 | 8.817 | 89.981 | 81.978 | controls |
| owner-race | 768 | direct envelope | 2,306 | 498,114 | 5.750 | 75.709 | 61.006 | 4/4 / 4/4 / 4/4 |
| owner-race | 768 | coalesced envelope | 16 | 498,114 | 5.628 | 68.290 | 57.139 | 4/4 / 4/4 / 4/4 |

Condition is items per signed TLS HTTP/2 request, not client count.
All arms returned exact bytes/status/order, with active path and outer
Write calls verified. Writes are application calls, not network packets.
The 40-item case remained buffered in all arms. At 768 tiny items the
direct emission's CPU median exceeded buffered stock ordinarily despite
lower allocation. Coalescing produced 16 writes instead of 2,306,
5.036 versus 8.253 MB allocated, and 8.123 versus 10.273 ms median wall
against known-length buffered controls. It beat both controls on all
four ordinary/race 768-item rounds. Within this specific high-fanout
shape the modest 32 KiB grouping buffer is worth the fewer calls.
This does not authorize coalescing duplicate logical lookups across
mutable object state. Select grouping only for wide many-tiny-item
envelopes and leave a handful of large bodies on the direct writer.
