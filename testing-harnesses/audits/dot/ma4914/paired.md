# MA4914: paired exact scan measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 0 | buffered controls | n/a | 1,697 | 6.062 | n/a | 12.089 | 7.724 | controls |
| owner-focus | 0 | stream decoded history | n/a | 1,697 | 5.697 | n/a | 13.133 | 8.197 | 5/5 / 3/5 / 3/5 |
| owner-focus | 0 | count folded values | n/a | 1,697 | 5.309 | n/a | 10.168 | 6.665 | 5/5 / 4/5 / 3/5 |
| owner-focus | 1 | buffered controls | n/a | 1,730 | 6.069 | n/a | 12.678 | 8.529 | controls |
| owner-focus | 1 | stream decoded history | n/a | 1,730 | 5.697 | n/a | 10.018 | 6.564 | 5/5 / 4/5 / 4/5 |
| owner-focus | 1 | count folded values | n/a | 1,730 | 5.309 | n/a | 10.422 | 7.031 | 5/5 / 2/5 / 4/5 |
| owner-focus | 2 | buffered controls | n/a | 1,680 | 6.069 | n/a | 13.342 | 8.606 | controls |
| owner-focus | 2 | stream decoded history | n/a | 1,680 | 5.697 | n/a | 10.909 | 7.222 | 5/5 / 2/5 / 2/5 |
| owner-focus | 2 | count folded values | n/a | 1,680 | 5.302 | n/a | 12.790 | 7.969 | 5/5 / 1/5 / 1/5 |
| owner-race | 0 | buffered controls | n/a | 1,697 | 6.357 | n/a | 78.970 | 56.827 | controls |
| owner-race | 0 | stream decoded history | n/a | 1,697 | 5.980 | n/a | 78.663 | 56.158 | 5/5 / 3/5 / 3/5 |
| owner-race | 0 | count folded values | n/a | 1,697 | 5.593 | n/a | 86.476 | 61.801 | 5/5 / 2/5 / 2/5 |
| owner-race | 1 | buffered controls | n/a | 1,730 | 6.353 | n/a | 83.797 | 60.280 | controls |
| owner-race | 1 | stream decoded history | n/a | 1,730 | 5.980 | n/a | 83.274 | 58.804 | 5/5 / 2/5 / 2/5 |
| owner-race | 1 | count folded values | n/a | 1,730 | 5.585 | n/a | 78.441 | 55.936 | 5/5 / 2/5 / 3/5 |
| owner-race | 2 | buffered controls | n/a | 1,680 | 6.345 | n/a | 85.656 | 61.127 | controls |
| owner-race | 2 | stream decoded history | n/a | 1,680 | 5.980 | n/a | 107.527 | 71.809 | 5/5 / 1/5 / 1/5 |
| owner-race | 2 | count folded values | n/a | 1,680 | 5.593 | n/a | 95.172 | 63.589 | 5/5 / 1/5 / 1/5 |
