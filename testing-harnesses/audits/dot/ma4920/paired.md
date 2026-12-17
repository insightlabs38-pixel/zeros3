# MA4920: paired exact scan measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 1 | buffered controls | n/a | n/a | 1.856 | n/a | 2.508 | 1.778 | controls |
| owner-focus | 1 | grow only on insertion | n/a | n/a | 1.857 | n/a | 2.879 | 1.989 | 1/5 / 2/5 / 2/5 |
| owner-focus | 2 | buffered controls | n/a | n/a | 1.892 | n/a | 3.011 | 1.999 | controls |
| owner-focus | 2 | grow only on insertion | n/a | n/a | 1.879 | n/a | 2.356 | 1.670 | 5/5 / 1/5 / 1/5 |
| owner-focus | 3 | buffered controls | n/a | n/a | 1.986 | n/a | 3.261 | 2.159 | controls |
| owner-focus | 3 | grow only on insertion | n/a | n/a | 1.982 | n/a | 3.206 | 2.154 | 3/5 / 2/5 / 1/5 |
| owner-race | 1 | buffered controls | n/a | n/a | 1.896 | n/a | 28.239 | 20.032 | controls |
| owner-race | 1 | grow only on insertion | n/a | n/a | 1.900 | n/a | 25.735 | 18.287 | 1/5 / 1/5 / 1/5 |
| owner-race | 2 | buffered controls | n/a | n/a | 1.932 | n/a | 22.808 | 17.217 | controls |
| owner-race | 2 | grow only on insertion | n/a | n/a | 1.916 | n/a | 22.372 | 16.684 | 4/5 / 1/5 / 1/5 |
| owner-race | 3 | buffered controls | n/a | n/a | 2.023 | n/a | 26.430 | 19.644 | controls |
| owner-race | 3 | grow only on insertion | n/a | n/a | 2.027 | n/a | 29.471 | 20.197 | 1/5 / 2/5 / 2/5 |
