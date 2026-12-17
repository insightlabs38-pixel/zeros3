# MA4892: paired signed measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---|
| owner-focus | work 0, 1 clients | typed capture controls | n/a | 4,970 | 0.091 | 0.633 | 0.497 | controls |
| owner-focus | work 0, 1 clients | compact capture | n/a | 4,970 | 0.078 | 0.434 | 0.393 | 2/3 / 2/3 / 3/3 |
| owner-focus | work 0, 1 clients | compact presized capture | n/a | 4,970 | 0.075 | 0.583 | 0.512 | 1/3 / 1/3 / 1/3 |
| owner-focus | work 0, 4 clients | typed capture controls | n/a | 4,970 | 0.286 | 1.381 | 0.831 | controls |
| owner-focus | work 0, 4 clients | compact capture | n/a | 4,970 | 0.293 | 1.358 | 0.772 | 0/3 / 1/3 / 2/3 |
| owner-focus | work 0, 4 clients | compact presized capture | n/a | 4,970 | 0.288 | 0.900 | 0.616 | 1/3 / 2/3 / 2/3 |
| owner-focus | work 1, 1 clients | typed capture controls | n/a | 968,609 | 8.501 | 20.457 | 14.678 | controls |
| owner-focus | work 1, 1 clients | compact capture | n/a | 968,609 | 6.526 | 16.985 | 11.003 | 3/3 / 2/3 / 3/3 |
| owner-focus | work 1, 1 clients | compact presized capture | n/a | 968,609 | 4.681 | 9.825 | 6.397 | 3/3 / 3/3 / 3/3 |
| owner-focus | work 1, 4 clients | typed capture controls | n/a | 968,609 | 32.142 | 45.310 | 24.281 | controls |
| owner-focus | work 1, 4 clients | compact capture | n/a | 968,609 | 24.262 | 39.180 | 21.753 | 3/3 / 2/3 / 2/3 |
| owner-focus | work 1, 4 clients | compact presized capture | n/a | 968,609 | 17.176 | 29.740 | 16.550 | 3/3 / 3/3 / 3/3 |
| owner-race | work 0, 1 clients | typed capture controls | n/a | 4,970 | 0.116 | 1.880 | 1.797 | controls |
| owner-race | work 0, 1 clients | compact capture | n/a | 4,970 | 0.106 | 1.770 | 1.579 | 1/3 / 1/3 / 2/3 |
| owner-race | work 0, 1 clients | compact presized capture | n/a | 4,970 | 0.098 | 1.557 | 1.328 | 2/3 / 2/3 / 2/3 |
| owner-race | work 0, 4 clients | typed capture controls | n/a | 4,970 | 0.398 | 6.968 | 3.571 | controls |
| owner-race | work 0, 4 clients | compact capture | n/a | 4,970 | 0.405 | 6.331 | 3.286 | 1/3 / 2/3 / 1/3 |
| owner-race | work 0, 4 clients | compact presized capture | n/a | 4,970 | 0.419 | 7.922 | 4.046 | 0/3 / 1/3 / 0/3 |
| owner-race | work 1, 1 clients | typed capture controls | n/a | 968,609 | 10.456 | 81.963 | 68.737 | controls |
| owner-race | work 1, 1 clients | compact capture | n/a | 968,609 | 7.011 | 64.103 | 46.674 | 3/3 / 3/3 / 3/3 |
| owner-race | work 1, 1 clients | compact presized capture | n/a | 968,609 | 4.928 | 65.016 | 48.673 | 3/3 / 3/3 / 3/3 |
| owner-race | work 1, 4 clients | typed capture controls | n/a | 968,609 | 37.758 | 583.843 | 298.368 | controls |
| owner-race | work 1, 4 clients | compact capture | n/a | 968,609 | 27.217 | 441.855 | 225.395 | 3/3 / 2/3 / 2/3 |
| owner-race | work 1, 4 clients | compact presized capture | n/a | 968,609 | 18.180 | 355.828 | 184.111 | 3/3 / 3/3 / 3/3 |

Both controls use the same MA4886 outer envelope, with the original
typed inner capture. This isolates typed expansion and buffer growth.
Signed TLS HTTP/2 mixed current/retained/missing and escaped data,
actual compact/reserve activation, existing 413 rejection, legal
near-limit early close, exact bodies, and native race all checked.

Scripted 4-client wide medians: 32.142 to 17.176 MB allocated and
24.281 to 16.550 ms ordinary wall for compact + exact-sized capture;
37.758 to 18.180 MB and 298.368 to 184.111 ms under race. The
presized arm wins all six paired wide CPU/wall/alloc comparisons
across the two lanes at four clients. Small active counts are zero;
their timing variation is not a regression in a selected branch.

Select exact presizing for the existing internal capture only,
never a generic ownership or early HTTP admission change. Carry from
pristine and repeat the full scoped gates with MA4880/MA4894 if the
independent small-fanout producer qualifies. No merge or default claim.
