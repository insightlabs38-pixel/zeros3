# MA4936: paired exact scan measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 0 | stock controls | n/a | 1,697 | 6.062 | n/a | 20.529 | 14.126 | controls |
| owner-focus | 0 | stream decoded history | n/a | 1,697 | 5.689 | n/a | 13.130 | 8.796 | 5/5 / 4/5 / 4/5 |
| owner-focus | 0 | root reader totals | n/a | 1,697 | 4.888 | n/a | 12.795 | 8.102 | 5/5 / 3/5 / 4/5 |
| owner-focus | 0 | root reader projected totals | n/a | 1,697 | 4.888 | n/a | 17.081 | 10.832 | 5/5 / 2/5 / 2/5 |
| owner-focus | 1 | stock controls | n/a | 1,730 | 6.057 | n/a | 12.980 | 8.610 | controls |
| owner-focus | 1 | stream decoded history | n/a | 1,730 | 5.680 | n/a | 12.547 | 8.538 | 5/5 / 3/5 / 1/5 |
| owner-focus | 1 | root reader totals | n/a | 1,730 | 4.896 | n/a | 15.356 | 9.545 | 5/5 / 2/5 / 2/5 |
| owner-focus | 1 | root reader projected totals | n/a | 1,730 | 4.888 | n/a | 13.157 | 8.212 | 5/5 / 2/5 / 2/5 |
| owner-focus | 2 | stock controls | n/a | 1,680 | 6.053 | n/a | 13.877 | 8.856 | controls |
| owner-focus | 2 | stream decoded history | n/a | 1,680 | 5.680 | n/a | 11.961 | 7.757 | 5/5 / 2/5 / 2/5 |
| owner-focus | 2 | root reader totals | n/a | 1,680 | 4.888 | n/a | 12.539 | 8.071 | 5/5 / 2/5 / 2/5 |
| owner-focus | 2 | root reader projected totals | n/a | 1,680 | 4.888 | n/a | 14.668 | 8.808 | 5/5 / 2/5 / 2/5 |
| owner-race | 0 | stock controls | n/a | 1,697 | 6.357 | n/a | 92.398 | 66.792 | controls |
| owner-race | 0 | stream decoded history | n/a | 1,697 | 5.980 | n/a | 92.402 | 66.525 | 5/5 / 2/5 / 2/5 |
| owner-race | 0 | root reader totals | n/a | 1,697 | 5.187 | n/a | 80.979 | 61.758 | 5/5 / 4/5 / 4/5 |
| owner-race | 0 | root reader projected totals | n/a | 1,697 | 5.195 | n/a | 81.477 | 56.421 | 5/5 / 4/5 / 4/5 |
| owner-race | 1 | stock controls | n/a | 1,730 | 6.361 | n/a | 97.308 | 69.704 | controls |
| owner-race | 1 | stream decoded history | n/a | 1,730 | 5.989 | n/a | 99.111 | 70.717 | 5/5 / 2/5 / 2/5 |
| owner-race | 1 | root reader totals | n/a | 1,730 | 5.196 | n/a | 87.985 | 60.683 | 5/5 / 4/5 / 4/5 |
| owner-race | 1 | root reader projected totals | n/a | 1,730 | 5.196 | n/a | 86.297 | 60.589 | 5/5 / 4/5 / 4/5 |
| owner-race | 2 | stock controls | n/a | 1,680 | 6.357 | n/a | 90.128 | 64.696 | controls |
| owner-race | 2 | stream decoded history | n/a | 1,680 | 5.988 | n/a | 89.619 | 65.338 | 5/5 / 3/5 / 2/5 |
| owner-race | 2 | root reader totals | n/a | 1,680 | 5.187 | n/a | 83.324 | 57.020 | 5/5 / 5/5 / 5/5 |
| owner-race | 2 | root reader projected totals | n/a | 1,680 | 5.195 | n/a | 88.965 | 61.998 | 5/5 / 3/5 / 3/5 |
