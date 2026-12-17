# MA4942: paired exact scan measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 1 | stock controls | n/a | n/a | 0.000 | n/a | 0.192 | 0.163 | controls |
| owner-focus | 1 | shared validator callback | n/a | n/a | 0.000 | n/a | 0.198 | 0.165 | 0/5 / 0/5 / 0/5 |
| owner-focus | 1 | shared totals | n/a | n/a | 0.000 | n/a | 0.199 | 0.164 | 0/5 / 0/5 / 0/5 |
| owner-focus | 24 | stock controls | n/a | n/a | 0.000 | n/a | 0.917 | 0.807 | controls |
| owner-focus | 24 | shared validator callback | n/a | n/a | 0.000 | n/a | 1.082 | 0.948 | 0/5 / 0/5 / 0/5 |
| owner-focus | 24 | shared totals | n/a | n/a | 0.000 | n/a | 0.890 | 0.786 | 0/5 / 2/5 / 1/5 |
| owner-focus | 2,048 | stock controls | n/a | n/a | 0.000 | n/a | 3.990 | 3.939 | controls |
| owner-focus | 2,048 | shared validator callback | n/a | n/a | 0.000 | n/a | 4.457 | 4.414 | 0/5 / 2/5 / 2/5 |
| owner-focus | 2,048 | shared totals | n/a | n/a | 0.000 | n/a | 3.778 | 3.705 | 0/5 / 3/5 / 4/5 |
| owner-race | 1 | stock controls | n/a | n/a | 0.000 | n/a | 0.946 | 0.936 | controls |
| owner-race | 1 | shared validator callback | n/a | n/a | 0.000 | n/a | 0.925 | 0.917 | 0/5 / 0/5 / 0/5 |
| owner-race | 1 | shared totals | n/a | n/a | 0.000 | n/a | 0.911 | 0.902 | 0/5 / 2/5 / 2/5 |
| owner-race | 24 | stock controls | n/a | n/a | 0.000 | n/a | 13.409 | 13.992 | controls |
| owner-race | 24 | shared validator callback | n/a | n/a | 0.000 | n/a | 18.763 | 18.632 | 0/5 / 0/5 / 0/5 |
| owner-race | 24 | shared totals | n/a | n/a | 0.000 | n/a | 13.516 | 13.440 | 0/5 / 1/5 / 2/5 |
| owner-race | 2,048 | stock controls | n/a | n/a | 0.000 | n/a | 71.489 | 71.202 | controls |
| owner-race | 2,048 | shared validator callback | n/a | n/a | 0.000 | n/a | 69.532 | 69.068 | 0/5 / 2/5 / 2/5 |
| owner-race | 2,048 | shared totals | n/a | n/a | 0.000 | n/a | 69.475 | 69.395 | 0/5 / 3/5 / 3/5 |
