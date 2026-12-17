# LR1194: paired signed measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| probe | 100 | buffered controls | n/a | 229,547 | 2.317 | n/a | 5.114 | 20.860 | controls |
| probe | 100 | raw unknown length | n/a | 229,547 | 3.190 | n/a | 5.237 | 20.789 | 1/4 / 2/4 / 2/4 |
| probe | 100 | pooled gzip | n/a | 97,571 | 4.312 | n/a | 7.252 | 12.369 | 0/4 / 1/4 / 4/4 |
| probe | 100 | retained gzip | n/a | 97,571 | 3.216 | n/a | 9.788 | 13.665 | 0/4 / 0/4 / 4/4 |
| probe | 400 | buffered controls | n/a | 229,547 | 2.980 | n/a | 5.248 | 7.258 | controls |
| probe | 400 | raw unknown length | n/a | 229,547 | 2.614 | n/a | 4.649 | 6.992 | 1/4 / 1/4 / 1/4 |
| probe | 400 | pooled gzip | n/a | 97,571 | 3.748 | n/a | 7.502 | 7.211 | 0/4 / 1/4 / 1/4 |
| probe | 400 | retained gzip | n/a | 97,571 | 3.275 | n/a | 8.454 | 7.869 | 0/4 / 0/4 / 1/4 |
| probe | 1,000 | buffered controls | n/a | 229,547 | 2.980 | n/a | 4.385 | 4.575 | controls |
| probe | 1,000 | raw unknown length | n/a | 229,547 | 3.232 | n/a | 4.160 | 5.116 | 1/4 / 1/4 / 0/4 |
| probe | 1,000 | pooled gzip | n/a | 97,571 | 3.191 | n/a | 7.334 | 6.805 | 0/4 / 0/4 / 0/4 |
| probe | 1,000 | retained gzip | n/a | 97,571 | 3.297 | n/a | 6.766 | 6.636 | 0/4 / 0/4 / 0/4 |
