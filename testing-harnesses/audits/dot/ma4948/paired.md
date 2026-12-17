# MA4948: paired exact scan measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 640 | stock controls | n/a | n/a | 12.575 | n/a | 12.806 | 11.493 | controls |
| owner-focus | 640 | sized checkpoint validator | n/a | n/a | 12.572 | n/a | 13.734 | 11.731 | 3/6 / 1/6 / 1/6 |
| owner-race | 640 | stock controls | n/a | n/a | 14.686 | n/a | 100.088 | 85.568 | controls |
| owner-race | 640 | sized checkpoint validator | n/a | n/a | 14.682 | n/a | 96.046 | 84.366 | 2/6 / 3/6 / 3/6 |
