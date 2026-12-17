# MA4918: paired exact scan measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 1 | buffered controls | n/a | n/a | 1.047 | n/a | 1.008 | 0.782 | controls |
| owner-focus | 1 | grouped history | n/a | n/a | 1.050 | n/a | 0.909 | 0.706 | 2/5 / 3/5 / 3/5 |
| owner-focus | 12 | buffered controls | n/a | n/a | 5.508 | n/a | 13.929 | 8.605 | controls |
| owner-focus | 12 | grouped history | n/a | n/a | 5.179 | n/a | 10.153 | 6.656 | 5/5 / 2/5 / 2/5 |
| owner-race | 1 | buffered controls | n/a | n/a | 1.087 | n/a | 8.274 | 6.352 | controls |
| owner-race | 1 | grouped history | n/a | n/a | 1.087 | n/a | 9.523 | 7.033 | 0/5 / 0/5 / 1/5 |
| owner-race | 12 | buffered controls | n/a | n/a | 5.843 | n/a | 70.775 | 50.588 | controls |
| owner-race | 12 | grouped history | n/a | n/a | 5.515 | n/a | 90.149 | 57.878 | 5/5 / 1/5 / 1/5 |
