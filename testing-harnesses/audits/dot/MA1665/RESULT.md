# MA1665 | Fully signed first-page holdout narrows the listing change

Actual DF77/78 shared open, 4,600 objects in a wide bucket, plus a seven-object bucket. Compare stock, bounded contents reservation, and reservation plus batched decoded entries. Time independent signed HTTP including exact XML and manifest timestamps. Validate all 3,024 timed responses against per-workload stock digests.

| Workload | Median allocated B/request, stock / reserve / slab | Allocations/request, stock / reserve / slab |
|---|---:|---:|
| Plain 1,000 entries | 1,141,456 / 1,106,630 / 1,108,892 | 6,154 / 6,144 / 5,145 |
| Small seven entries | 22,686 / 22,497 / 22,544 | 182 / 179 / 173 |
| Prefix | 595,808 / 595,735 / 595,771 | 3,237 / 3,236 / 3,236 |
| Delimiter | 18,920 / 18,926 / 18,926 | 201 / 201 / 201 |

The bounded reservation avoids about 35 KiB per 1,000-entry response. Signed median CPU changes were small in the target lane (stock 1.86 ms, reserve 1.87 ms, slab 1.80 ms); no tail claim. Slab makes fewer allocations but uses more cumulative bytes than plain reservation and is not required for the latter. Qualify only the small, bounded reservation in MA1667; leave cursor and slab as experiments.
