# MA4912: paired exact stats measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 0 | buffered controls | n/a | 1,679 | 2.534 | n/a | 7.485 | 4.683 | controls |
| owner-focus | 0 | stream current views | n/a | 1,679 | 2.479 | n/a | 6.055 | 4.120 | 5/5 / 3/5 / 3/5 |
| owner-focus | 0 | stream history views | n/a | 1,679 | 2.364 | n/a | 6.422 | 4.301 | 5/5 / 2/5 / 2/5 |
| owner-focus | 0 | both streamed views | n/a | 1,679 | 2.317 | n/a | 6.032 | 3.926 | 5/5 / 3/5 / 3/5 |
| owner-focus | 1 | buffered controls | n/a | 1,705 | 2.534 | n/a | 6.679 | 4.501 | controls |
| owner-focus | 1 | stream current views | n/a | 1,705 | 2.479 | n/a | 5.925 | 4.119 | 5/5 / 2/5 / 2/5 |
| owner-focus | 1 | stream history views | n/a | 1,705 | 2.373 | n/a | 5.960 | 4.106 | 5/5 / 2/5 / 2/5 |
| owner-focus | 1 | both streamed views | n/a | 1,705 | 2.317 | n/a | 6.125 | 4.327 | 5/5 / 1/5 / 1/5 |
| owner-focus | 2 | buffered controls | n/a | 1,677 | 2.534 | n/a | 6.521 | 4.631 | controls |
| owner-focus | 2 | stream current views | n/a | 1,677 | 2.487 | n/a | 6.066 | 4.337 | 5/5 / 2/5 / 2/5 |
| owner-focus | 2 | stream history views | n/a | 1,677 | 2.372 | n/a | 6.033 | 4.204 | 5/5 / 3/5 / 2/5 |
| owner-focus | 2 | both streamed views | n/a | 1,677 | 2.325 | n/a | 6.137 | 4.171 | 5/5 / 3/5 / 3/5 |
| owner-race | 0 | buffered controls | n/a | 1,679 | 2.686 | n/a | 40.640 | 29.655 | controls |
| owner-race | 0 | stream current views | n/a | 1,679 | 2.630 | n/a | 39.250 | 27.318 | 5/5 / 4/5 / 4/5 |
| owner-race | 0 | stream history views | n/a | 1,679 | 2.532 | n/a | 40.393 | 29.030 | 5/5 / 2/5 / 2/5 |
| owner-race | 0 | both streamed views | n/a | 1,679 | 2.469 | n/a | 43.938 | 31.440 | 5/5 / 1/5 / 1/5 |
| owner-race | 1 | buffered controls | n/a | 1,705 | 2.686 | n/a | 35.059 | 25.351 | controls |
| owner-race | 1 | stream current views | n/a | 1,705 | 2.630 | n/a | 34.573 | 25.140 | 5/5 / 2/5 / 2/5 |
| owner-race | 1 | stream history views | n/a | 1,705 | 2.532 | n/a | 32.761 | 24.366 | 5/5 / 4/5 / 4/5 |
| owner-race | 1 | both streamed views | n/a | 1,705 | 2.477 | n/a | 31.137 | 23.398 | 5/5 / 3/5 / 3/5 |
| owner-race | 2 | buffered controls | n/a | 1,677 | 2.685 | n/a | 37.166 | 26.379 | controls |
| owner-race | 2 | stream current views | n/a | 1,677 | 2.631 | n/a | 39.107 | 27.561 | 5/5 / 2/5 / 2/5 |
| owner-race | 2 | stream history views | n/a | 1,677 | 2.524 | n/a | 36.558 | 25.929 | 5/5 / 2/5 / 2/5 |
| owner-race | 2 | both streamed views | n/a | 1,677 | 2.477 | n/a | 39.028 | 27.230 | 5/5 / 1/5 / 1/5 |
