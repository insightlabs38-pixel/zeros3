# MA4904: paired signed measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 15 | buffered controls | n/a | n/a | 143.785 | 4.200 | 151.628 | 99.255 | controls |
| owner-focus | 15 | IndexAny case check | n/a | n/a | 134.104 | 7.050 | 148.507 | 91.312 | 4/4 / 2/4 / 3/4 |
| owner-focus | 15 | scalar case check | n/a | n/a | 132.251 | 1.251 | 150.381 | 93.689 | 4/4 / 2/4 / 2/4 |
| owner-race | 15 | buffered controls | n/a | n/a | 156.655 | 4.203 | 3,967.334 | 2,462.886 | controls |
| owner-race | 15 | IndexAny case check | n/a | n/a | 141.097 | 1.296 | 3,875.162 | 2,421.290 | 4/4 / 2/4 / 2/4 |
| owner-race | 15 | scalar case check | n/a | n/a | 146.091 | 4.580 | 3,880.633 | 2,417.384 | 3/4 / 1/4 / 2/4 |
