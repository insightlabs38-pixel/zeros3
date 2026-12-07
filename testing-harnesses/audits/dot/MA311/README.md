# MA311: Require concentrated repeated misses, not only a second miss

**Promising on one-page objects; no change to production.** Gates use the
last 64 cache observations. An object on an observed repeated miss can
evict inherited data first only if that window has ≥16 repeated misses
and ≤16 hits, or the tighter 24/8 setting. No tuning after the added
thin-overlap and burst-skew holdouts.

| Budget / case | Stock misses | 16/16 | 24/8 |
|---|---:|---:|---:|
| 8 MiB disjoint recurring | 1,520 | 738 | 779 |
| 8 MiB half overlap | 1,330 | 559 | 559 |
| 8 MiB returning skew | 212 | 212 | 212 |
| 32 MiB disjoint recurring | 5,720 | 2,906 | 2,906 |
| 32 MiB half overlap | 5,005 | 1,535 | 1,535 |
| 32 MiB one-pass scan, old returns | 1,430 | 1,430 | 1,430 |
| 32 MiB bursty skew holdout | 668 | 668 | 668 |
| 32 MiB 1/8 overlap holdout | 5,541 | 2,563 | 2,563 |

60 native cache cohorts, all hits checked against original page bytes. The
larger-than-cache looping scan still misses every time. It can emit many
eligible flags, so admission frequency isn't equivalent to a benefit.
Where a single object spans many pages, two misses to the object's name
may refer to different pages, not reuse. Test slot identity and mixed
allocation sizes before any integrated patch or policy selection.
