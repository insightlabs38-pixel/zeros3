# LR148: Page-proof cache admission for repeated ordered snapshot scans

**PROMISING** for hash-ranked admission as a native experiment, not a
default. The existing page and fragment caches retain the first
entries that fit. History scans can keep a changing prefix and miss
a reusable tail. But ordinary LRU and FIFO also thrash when a scan
exceeds the charged cache. Keep verifying every source page and
measure only avoidable decode/re-encode work.

Seven generated histories, 91 actual paged snapshots, 12,172
authenticated page visits; 343 replay cells across seven budgets
and seven policies. Use native decoded and fragment charge, two
separate caches, unchanged 64 slots each. Frozen [PLAN.md](PLAN.md)
applied before viewing any replay. [SOURCES.md](SOURCES.md) links four
full 2026 sources and explains why network cache hit metrics do not apply.

Key results at 2 MiB per cache (change from stock first-fill):
| Policy / history | Rows decoded | Fragment bytes recreated |
|---|---:|---:|
| LRU / stable | +122.7% | +147.9% |
| Epoch-2 / rolling | -32.7% | -36.4% |
| Epoch-2 / holdout mixed | -7.5% | -7.9% |
| Ghost gate / stable | +11.2% | +13.4% |
| Hash rank / stable | +0.1% | -7.2% |
| Hash rank / holdout mixed | -10.6% | -10.7% |
| Hash rank / holdout shift | -0.9% | -1.0% |

Hash rank meets the predeclared screen. All policies still read exactly
the same number of source bytes. Stable hash order is only an admission
hint; digest equality remains full width. Epoch admission solved a
different shape and did not pass the benefit threshold on the holdout.
The ghost gate's shifted holdout win does not justify its stable
regression or its extra memory by the frozen rule.

Follow up with actual paged catalog summaries and independent
stock A/A. Batched decode counts are proxies, not timing or storage
results. Measure bookkeeping inside the same held heap budget and
verify ordinary corrupted-file diagnostics after any eviction.
