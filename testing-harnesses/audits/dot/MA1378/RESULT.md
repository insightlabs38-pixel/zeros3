# MA1378: reuse owned LIST keys for cursor and group boundaries

Test-only variant of the key scan on DF71/72 + MA1375. Reuse the exact owned string already stored in the result for the continuation cursor and last emitted delimiter group. On a repeated folded key, reuse that group string for the prefix-end seek. Same ordered pages and cursor progression on all direct checks at limits 1, 31, and 1,000.

| Reopened namespace lane | Baseline / candidate wall median | Allocated bytes per first page | Faster pairs |
|---|---:|---:|---:|
| Short flat, 1,000 objects | 93 / 89 µs | 83,772 / 83,725 | 6/7 |
| Long flat, 1,000 objects | 643 / 579 µs | 958,389 / 956,597 | 5/7 |
| Long groups, three members each | 1,092 / 1,050 µs | 648,700 / 646,588 | 4/7 |
| Dense long groups, 13 members each | 685 / 610 µs | 424,380 / 326,942 | 7/7 |

The clear saving is the eliminated extra prefix copy before seeks in long, dense groups. This is a scan benchmark, not a signed duration result. Next use unmodified release paths with mixed overlay/reopen and signed output controls; do not change the existing seek threshold based on this result.
