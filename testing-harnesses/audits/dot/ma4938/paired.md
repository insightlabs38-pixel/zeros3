# MA4938: paired exact scan measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 1 | stock controls | n/a | n/a | 0.000 | n/a | 0.157 | 0.125 | controls |
| owner-focus | 1 | shared root callback | n/a | n/a | 0.000 | n/a | 0.135 | 0.107 | 0/5 / 1/5 / 2/5 |
| owner-focus | 1 | shared totals | n/a | n/a | 0.000 | n/a | 0.126 | 0.098 | 0/5 / 3/5 / 4/5 |
| owner-focus | 24 | stock controls | n/a | n/a | 0.655 | n/a | 1.585 | 1.328 | controls |
| owner-focus | 24 | shared root callback | n/a | n/a | 0.655 | n/a | 1.540 | 1.426 | 0/5 / 1/5 / 1/5 |
| owner-focus | 24 | shared totals | n/a | n/a | 0.655 | n/a | 1.520 | 1.258 | 0/5 / 2/5 / 3/5 |
| owner-focus | 1,536 | stock controls | n/a | n/a | 2.621 | n/a | 5.186 | 5.138 | controls |
| owner-focus | 1,536 | shared root callback | n/a | n/a | 2.621 | n/a | 5.174 | 5.166 | 0/5 / 2/5 / 2/5 |
| owner-focus | 1,536 | shared totals | n/a | n/a | 2.621 | n/a | 4.593 | 4.549 | 0/5 / 4/5 / 4/5 |
| owner-race | 1 | stock controls | n/a | n/a | 0.000 | n/a | 0.951 | 0.941 | controls |
| owner-race | 1 | shared root callback | n/a | n/a | 0.000 | n/a | 0.946 | 0.937 | 0/5 / 2/5 / 2/5 |
| owner-race | 1 | shared totals | n/a | n/a | 0.000 | n/a | 0.856 | 0.846 | 0/5 / 3/5 / 3/5 |
| owner-race | 24 | stock controls | n/a | n/a | 0.655 | n/a | 22.637 | 22.334 | controls |
| owner-race | 24 | shared root callback | n/a | n/a | 0.655 | n/a | 21.487 | 21.128 | 0/5 / 3/5 / 3/5 |
| owner-race | 24 | shared totals | n/a | n/a | 0.655 | n/a | 18.916 | 18.843 | 0/5 / 3/5 / 3/5 |
| owner-race | 1,536 | stock controls | n/a | n/a | 2.621 | n/a | 84.481 | 83.838 | controls |
| owner-race | 1,536 | shared root callback | n/a | n/a | 2.621 | n/a | 81.794 | 81.097 | 0/5 / 2/5 / 2/5 |
| owner-race | 1,536 | shared totals | n/a | n/a | 2.621 | n/a | 71.334 | 69.973 | 0/5 / 4/5 / 4/5 |
