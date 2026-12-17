# MA4924: paired signed measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 1 | buffered controls | n/a | n/a | 0.028 | n/a | 0.384 | 0.275 | controls |
| owner-focus | 1 | signals per submission | n/a | n/a | 0.030 | n/a | 0.338 | 0.262 | 1/4 / 3/4 / 3/4 |
| owner-focus | 1 | signals only for waiters | n/a | n/a | 0.027 | n/a | 0.464 | 0.312 | 3/4 / 2/4 / 2/4 |
| owner-focus | 128 | buffered controls | n/a | n/a | 0.420 | n/a | 1.263 | 0.843 | controls |
| owner-focus | 128 | signals per submission | n/a | n/a | 0.459 | n/a | 1.181 | 0.835 | 1/4 / 2/4 / 1/4 |
| owner-focus | 128 | signals only for waiters | n/a | n/a | 0.385 | n/a | 0.903 | 0.750 | 4/4 / 2/4 / 2/4 |
| owner-focus | 768 | buffered controls | n/a | n/a | 2.441 | n/a | 3.530 | 3.189 | controls |
| owner-focus | 768 | signals per submission | n/a | n/a | 2.343 | n/a | 3.402 | 2.826 | 3/4 / 1/4 / 3/4 |
| owner-focus | 768 | signals only for waiters | n/a | n/a | 2.358 | n/a | 2.592 | 2.372 | 3/4 / 2/4 / 2/4 |
| owner-race | 1 | buffered controls | n/a | n/a | 0.092 | n/a | 1.014 | 0.843 | controls |
| owner-race | 1 | signals per submission | n/a | n/a | 0.093 | n/a | 0.914 | 0.778 | 1/4 / 3/4 / 2/4 |
| owner-race | 1 | signals only for waiters | n/a | n/a | 0.035 | n/a | 0.999 | 0.937 | 1/4 / 2/4 / 1/4 |
| owner-race | 128 | buffered controls | n/a | n/a | 0.504 | n/a | 4.268 | 3.573 | controls |
| owner-race | 128 | signals per submission | n/a | n/a | 0.468 | n/a | 4.294 | 3.719 | 2/4 / 1/4 / 1/4 |
| owner-race | 128 | signals only for waiters | n/a | n/a | 0.459 | n/a | 4.154 | 3.376 | 3/4 / 1/4 / 1/4 |
| owner-race | 768 | buffered controls | n/a | n/a | 2.546 | n/a | 17.475 | 15.904 | controls |
| owner-race | 768 | signals per submission | n/a | n/a | 2.502 | n/a | 20.081 | 18.497 | 2/4 / 0/4 / 0/4 |
| owner-race | 768 | signals only for waiters | n/a | n/a | 2.459 | n/a | 18.204 | 16.027 | 4/4 / 1/4 / 2/4 |
