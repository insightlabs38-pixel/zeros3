# MA1962: In-place digest partitioning accelerates large bundle plans

Partition the existing descriptor array by the first SHA byte,
then sort complete digests within each stripe. No shortened
comparison, duplicate-policy change or wire format change.
Five rotated repeats for 524,288 occurrence rows. Each result
exactly matches complete stock digest order and lengths.

| Digest distribution | Stock CPU ms | Prefix CPU ms | Exact unique rows |
|---|---:|---:|---:|
| Archive-derived, distinct | 185.50 | 119.05 | 524,288 |
| Sixteen repeat | 156.70 | 88.94 | 32,768 |
| Four hot | 33.28 | 15.41 | 4 |
| Repetitions late | 118.37 | 63.26 | 174,937 |
| Uniques late | 153.13 | 99.11 | 349,608 |
| One dense prefix, fallback | 186.32 | 182.00 | 524,288 |

Zero measured heap allocations in the timed partition and sort.
A sample-selected map charged 41.82 MB and slowed the late-unique
lane, so do not select that heuristic. Sizes and ordered-input
controls are separate before qualifying a production threshold.
