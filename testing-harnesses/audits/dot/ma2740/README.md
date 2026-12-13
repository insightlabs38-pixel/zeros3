# MA2740: publish real packs against the 8K registry

30 physical traces, 384 new plus 48 repeated publications each.
Every trace had an identical final tier/ID inventory within its
fixture, reopened all 384 new records and 128 sampled originals
exactly. Timed phases include actual staging, sync, file validation
and locator insertion, not fixture copying or reopen checks.

| Starting pack rows | Hint wall / stock | CPU ratio | Per-publication p95 ratio |
|---|---:|---:|---:|
| 768 (filter inactive) | 0.939 | 0.965 | 0.925 |
| 8,192 | 0.614 | 0.673 | 0.753 |
| 8,192 stock/stock placebo | 1.085 | 1.089 | 1.187 |

The filtered 8K fixture won all six pairs on wall, CPU and p95.
First operation remained mixed (1.080× paired median); per-run
maxima were higher in four of six pairs. That is consistent with
a cold/rebuild cost in the write path but does not establish a
tail regression across workloads. Candidate useful for the
qualified scale, not a reason to claim a small-store win.
Preserve and independently qualify the patch; next test moving
cold prefix construction outside the publication lock.
