# MA4928: paired signed measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 1 | stock controls | n/a | n/a | 0.208 | n/a | 1.194 | 0.727 | controls |
| owner-focus | 1 | signals per submission | n/a | n/a | 0.213 | n/a | 1.004 | 0.561 | 2/4 / 2/4 / 3/4 |
| owner-focus | 1 | signals only for waiters | n/a | n/a | 0.213 | n/a | 1.269 | 0.697 | 1/4 / 1/4 / 3/4 |
| owner-focus | 96 | stock controls | n/a | n/a | 1.858 | n/a | 4.047 | 2.889 | controls |
| owner-focus | 96 | signals per submission | n/a | n/a | 1.883 | n/a | 4.894 | 3.437 | 0/4 / 1/4 / 1/4 |
| owner-focus | 96 | signals only for waiters | n/a | n/a | 1.805 | n/a | 4.453 | 3.079 | 2/4 / 2/4 / 2/4 |
| owner-race | 1 | stock controls | n/a | n/a | 0.411 | n/a | 6.630 | 3.471 | controls |
| owner-race | 1 | signals per submission | n/a | n/a | 0.307 | n/a | 6.486 | 3.461 | 3/4 / 1/4 / 1/4 |
| owner-race | 1 | signals only for waiters | n/a | n/a | 0.429 | n/a | 5.751 | 3.110 | 1/4 / 2/4 / 2/4 |
| owner-race | 96 | stock controls | n/a | n/a | 2.158 | n/a | 24.608 | 19.267 | controls |
| owner-race | 96 | signals per submission | n/a | n/a | 2.161 | n/a | 24.351 | 19.030 | 1/4 / 1/4 / 1/4 |
| owner-race | 96 | signals only for waiters | n/a | n/a | 2.123 | n/a | 25.620 | 19.106 | 2/4 / 1/4 / 1/4 |
