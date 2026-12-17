# MA4916: paired exact scan measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 0 | buffered controls | n/a | n/a | 7.063 | n/a | 25.034 | 22.463 | controls |
| owner-focus | 0 | two workers | n/a | n/a | 7.108 | n/a | 27.791 | 22.299 | 0/5 / 0/5 / 2/5 |
| owner-focus | 0 | four workers | n/a | n/a | 7.133 | n/a | 29.749 | 22.008 | 0/5 / 0/5 / 3/5 |
| owner-focus | 1 | buffered controls | n/a | n/a | 7.180 | n/a | 25.202 | 22.808 | controls |
| owner-focus | 1 | two workers | n/a | n/a | 7.195 | n/a | 29.277 | 19.083 | 0/5 / 1/5 / 4/5 |
| owner-focus | 1 | four workers | n/a | n/a | 7.202 | n/a | 30.870 | 20.016 | 0/5 / 0/5 / 5/5 |
| owner-focus | 2 | buffered controls | n/a | n/a | 0.171 | n/a | 0.484 | 0.480 | controls |
| owner-focus | 2 | two workers | n/a | n/a | 0.168 | n/a | 0.487 | 0.484 | 1/5 / 0/5 / 0/5 |
| owner-focus | 2 | four workers | n/a | n/a | 0.177 | n/a | 0.459 | 0.453 | 0/5 / 1/5 / 1/5 |
| owner-race | 0 | buffered controls | n/a | n/a | 7.572 | n/a | 86.624 | 81.187 | controls |
| owner-race | 0 | two workers | n/a | n/a | 7.607 | n/a | 109.263 | 94.931 | 0/5 / 0/5 / 0/5 |
| owner-race | 0 | four workers | n/a | n/a | 7.705 | n/a | 108.829 | 92.945 | 1/5 / 0/5 / 0/5 |
| owner-race | 1 | buffered controls | n/a | n/a | 7.180 | n/a | 96.624 | 91.245 | controls |
| owner-race | 1 | two workers | n/a | n/a | 7.196 | n/a | 103.038 | 86.038 | 0/5 / 0/5 / 3/5 |
| owner-race | 1 | four workers | n/a | n/a | 7.202 | n/a | 110.718 | 91.776 | 0/5 / 0/5 / 2/5 |
| owner-race | 2 | buffered controls | n/a | n/a | 0.428 | n/a | 2.262 | 2.188 | controls |
| owner-race | 2 | two workers | n/a | n/a | 0.466 | n/a | 2.272 | 2.263 | 0/5 / 0/5 / 1/5 |
| owner-race | 2 | four workers | n/a | n/a | 0.417 | n/a | 2.313 | 2.233 | 2/5 / 1/5 / 0/5 |
