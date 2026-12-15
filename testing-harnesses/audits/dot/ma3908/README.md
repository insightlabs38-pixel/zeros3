# MA3908: exact small same-tier pack selection realizes the crossover
Three of eight matched real maintenance applications leave fewer
pack-file bytes and write fewer bytes than stock; five tie. Both
ordinary and race report exactly the same rows and exact reopened
survivors under deep verification. Source budget and estimated
stock stage cost remained hard constraints.

| Fixture/budget | Final pack lengths | Actual output write bytes |
|---|---:|---:|
| 0 / 80 KiB | 471,380→463,200 | 41,380→33,120 |
| 0 / 88 KiB | 471,380→463,200 | 41,380→33,120 |
| 1 / 152 KiB | 413,480→405,220 | 57,900→49,640 |

This experimental <=12 same-tier source picker leaves fully dead
packs outside rewrite cost and refuses optional raw-recompression
candidates. It finds the measured combination a single exchange
missed. These are pack-file lengths and writer bytes, not allocator
blocks or device writes. MA3918 scales real fixture sizes, records fs
allocated blocks and times selector overhead including baseline ties.
No production default/large-roster recommendation.
