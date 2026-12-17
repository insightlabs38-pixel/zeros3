# MA4908: paired signed measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 1 | buffered controls | n/a | 933 | 0.082 | n/a | 0.925 | 0.656 | controls |
| owner-focus | 1 | guarded typed-header sizing | n/a | 933 | 0.083 | n/a | 0.823 | 0.550 | 1/5 / 3/5 / 3/5 |
| owner-focus | 2 | buffered controls | n/a | 7,309 | 0.417 | n/a | 1.381 | 0.962 | controls |
| owner-focus | 2 | guarded typed-header sizing | n/a | 7,309 | 0.417 | n/a | 1.344 | 0.915 | 3/5 / 2/5 / 3/5 |
| owner-focus | 3 | buffered controls | n/a | 162,197 | 6.760 | n/a | 9.328 | 5.915 | controls |
| owner-focus | 3 | guarded typed-header sizing | n/a | 162,197 | 6.010 | n/a | 9.783 | 5.885 | 4/5 / 3/5 / 3/5 |
| owner-race | 1 | buffered controls | n/a | 933 | 0.122 | n/a | 3.525 | 2.323 | controls |
| owner-race | 1 | guarded typed-header sizing | n/a | 933 | 0.117 | n/a | 3.397 | 2.266 | 1/5 / 0/5 / 0/5 |
| owner-race | 2 | buffered controls | n/a | 7,309 | 0.535 | n/a | 9.508 | 6.631 | controls |
| owner-race | 2 | guarded typed-header sizing | n/a | 7,309 | 0.520 | n/a | 9.802 | 6.686 | 4/5 / 1/5 / 1/5 |
| owner-race | 3 | buffered controls | n/a | 162,197 | 6.891 | n/a | 161.387 | 103.412 | controls |
| owner-race | 3 | guarded typed-header sizing | n/a | 162,197 | 6.755 | n/a | 147.747 | 95.914 | 4/5 / 1/5 / 1/5 |
