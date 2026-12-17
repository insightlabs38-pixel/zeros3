# MA4944: paired exact scan measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 1 | stock controls | n/a | n/a | 0.000 | n/a | 0.148 | 0.109 | controls |
| owner-focus | 1 | direct sized callback | n/a | n/a | 0.000 | n/a | 0.119 | 0.097 | 0/5 / 2/5 / 2/5 |
| owner-focus | 1 | direct totals callback | n/a | n/a | 0.000 | n/a | 0.120 | 0.096 | 0/5 / 1/5 / 0/5 |
| owner-focus | 24 | stock controls | n/a | n/a | 0.000 | n/a | 0.895 | 0.802 | controls |
| owner-focus | 24 | direct sized callback | n/a | n/a | 0.000 | n/a | 1.026 | 0.904 | 0/5 / 1/5 / 1/5 |
| owner-focus | 24 | direct totals callback | n/a | n/a | 0.000 | n/a | 0.912 | 0.792 | 0/5 / 1/5 / 2/5 |
| owner-focus | 2,048 | stock controls | n/a | n/a | 0.000 | n/a | 3.604 | 3.564 | controls |
| owner-focus | 2,048 | direct sized callback | n/a | n/a | 0.000 | n/a | 3.525 | 3.519 | 0/5 / 2/5 / 2/5 |
| owner-focus | 2,048 | direct totals callback | n/a | n/a | 0.000 | n/a | 3.712 | 3.674 | 0/5 / 2/5 / 2/5 |
| owner-focus | 10,024 | stock controls | n/a | n/a | 0.655 | n/a | 1.006 | 1.002 | controls |
| owner-focus | 10,024 | direct sized callback | n/a | n/a | 0.655 | n/a | 1.117 | 1.112 | 0/5 / 0/5 / 0/5 |
| owner-focus | 10,024 | direct totals callback | n/a | n/a | 0.655 | n/a | 0.998 | 0.994 | 0/5 / 2/5 / 2/5 |
| owner-focus | 12,048 | stock controls | n/a | n/a | 3.492 | n/a | 6.925 | 5.865 | controls |
| owner-focus | 12,048 | direct sized callback | n/a | n/a | 3.492 | n/a | 6.543 | 5.921 | 0/5 / 2/5 / 1/5 |
| owner-focus | 12,048 | direct totals callback | n/a | n/a | 3.492 | n/a | 6.119 | 5.511 | 0/5 / 3/5 / 3/5 |
| owner-race | 1 | stock controls | n/a | n/a | 0.000 | n/a | 1.004 | 0.842 | controls |
| owner-race | 1 | direct sized callback | n/a | n/a | 0.000 | n/a | 0.874 | 0.806 | 0/5 / 2/5 / 2/5 |
| owner-race | 1 | direct totals callback | n/a | n/a | 0.000 | n/a | 1.119 | 0.952 | 0/5 / 1/5 / 0/5 |
| owner-race | 24 | stock controls | n/a | n/a | 0.000 | n/a | 11.579 | 11.511 | controls |
| owner-race | 24 | direct sized callback | n/a | n/a | 0.000 | n/a | 11.931 | 11.883 | 0/5 / 0/5 / 0/5 |
| owner-race | 24 | direct totals callback | n/a | n/a | 0.000 | n/a | 12.186 | 12.090 | 0/5 / 1/5 / 1/5 |
| owner-race | 2,048 | stock controls | n/a | n/a | 0.000 | n/a | 68.419 | 67.575 | controls |
| owner-race | 2,048 | direct sized callback | n/a | n/a | 0.000 | n/a | 69.036 | 68.820 | 0/5 / 1/5 / 1/5 |
| owner-race | 2,048 | direct totals callback | n/a | n/a | 0.000 | n/a | 84.166 | 83.993 | 0/5 / 1/5 / 1/5 |
| owner-race | 10,024 | stock controls | n/a | n/a | 0.655 | n/a | 19.327 | 19.031 | controls |
| owner-race | 10,024 | direct sized callback | n/a | n/a | 0.655 | n/a | 20.077 | 19.811 | 0/5 / 1/5 / 1/5 |
| owner-race | 10,024 | direct totals callback | n/a | n/a | 0.655 | n/a | 22.305 | 21.873 | 0/5 / 0/5 / 0/5 |
| owner-race | 12,048 | stock controls | n/a | n/a | 3.492 | n/a | 91.973 | 88.124 | controls |
| owner-race | 12,048 | direct sized callback | n/a | n/a | 3.492 | n/a | 91.588 | 88.671 | 0/5 / 1/5 / 1/5 |
| owner-race | 12,048 | direct totals callback | n/a | n/a | 3.492 | n/a | 82.436 | 79.754 | 0/5 / 2/5 / 2/5 |
