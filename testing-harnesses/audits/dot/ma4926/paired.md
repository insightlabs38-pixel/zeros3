# MA4926: paired exact scan measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 1 | stock controls | n/a | n/a | 0.056 | n/a | 0.114 | 0.101 | controls |
| owner-focus | 1 | shared typed decoder | n/a | n/a | 0.056 | n/a | 0.108 | 0.084 | 0/5 / 2/5 / 4/5 |
| owner-focus | 1 | shared totals decoder | n/a | n/a | 0.035 | n/a | 0.095 | 0.075 | 5/5 / 4/5 / 5/5 |
| owner-focus | 64 | stock controls | n/a | n/a | 2.707 | n/a | 1.638 | 1.615 | controls |
| owner-focus | 64 | shared typed decoder | n/a | n/a | 2.707 | n/a | 1.781 | 1.775 | 0/5 / 1/5 / 1/5 |
| owner-focus | 64 | shared totals decoder | n/a | n/a | 1.331 | n/a | 1.265 | 1.252 | 5/5 / 5/5 / 5/5 |
| owner-focus | 4,096 | stock controls | n/a | n/a | 8.176 | n/a | 11.126 | 7.838 | controls |
| owner-focus | 4,096 | shared typed decoder | n/a | n/a | 8.176 | n/a | 11.820 | 8.253 | 0/5 / 1/5 / 1/5 |
| owner-focus | 4,096 | shared totals decoder | n/a | n/a | 4.047 | n/a | 7.845 | 5.661 | 5/5 / 5/5 / 5/5 |
| owner-race | 1 | stock controls | n/a | n/a | 0.056 | n/a | 0.447 | 0.439 | controls |
| owner-race | 1 | shared typed decoder | n/a | n/a | 0.056 | n/a | 0.413 | 0.404 | 0/5 / 3/5 / 3/5 |
| owner-race | 1 | shared totals decoder | n/a | n/a | 0.035 | n/a | 0.434 | 0.425 | 5/5 / 2/5 / 2/5 |
| owner-race | 64 | stock controls | n/a | n/a | 2.707 | n/a | 23.707 | 23.216 | controls |
| owner-race | 64 | shared typed decoder | n/a | n/a | 2.707 | n/a | 22.181 | 22.066 | 0/5 / 2/5 / 2/5 |
| owner-race | 64 | shared totals decoder | n/a | n/a | 1.331 | n/a | 21.964 | 21.757 | 5/5 / 2/5 / 2/5 |
| owner-race | 4,096 | stock controls | n/a | n/a | 8.176 | n/a | 74.018 | 68.371 | controls |
| owner-race | 4,096 | shared typed decoder | n/a | n/a | 8.176 | n/a | 73.980 | 67.579 | 0/5 / 2/5 / 2/5 |
| owner-race | 4,096 | shared totals decoder | n/a | n/a | 4.047 | n/a | 60.721 | 56.471 | 5/5 / 4/5 / 4/5 |
