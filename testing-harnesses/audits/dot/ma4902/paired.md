# MA4902: paired signed measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 15 | buffered controls | n/a | 4,302,883 | 169.257 | n/a | 161.126 | 105.416 | controls |
| owner-focus | 15 | typed-header sizing | n/a | 4,302,883 | 143.182 | n/a | 150.387 | 94.047 | 5/5 / 3/5 / 3/5 |
| owner-race | 15 | buffered controls | n/a | 4,302,883 | 178.501 | n/a | 4,275.074 | 2,716.563 | controls |
| owner-race | 15 | typed-header sizing | n/a | 4,302,883 | 153.369 | n/a | 3,888.825 | 2,422.460 | 5/5 / 4/5 / 5/5 |
