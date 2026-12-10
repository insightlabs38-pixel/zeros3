# LR410: typed Parquet residency depends on useful hits

Native measurement on MA1085, seven packed roots with identical bytes and fetch receipts. Initial per-slice charging overcounted shared raw recipe aliases. Merging intervals and checking independently retained live heap put each wide root at **1.47 MB charged / 1.49 MB observed**, against ~162 KB serialized. Smaller recipe charges ranged 7–58 KB. Alias test and actual replay passed.

| Trace (96 reads except one-pass) | LRU budget | Useful result |
|---|---:|---|
| One wide root | 2 MiB | 95 hits; CPU −66%, allocation −64% |
| Two wide roots plus occasional small | 2 MiB | 15 hits; 81 admissions; CPU −23% in this matrix, with high churn |
| Two wide roots plus occasional small | 8 MiB | 89 hits; CPU −54%, allocation −43%, charged peak 3.11 MB |
| Mixed round robin | 2 MiB | 0 hits, 96 admissions, CPU flat, allocation +8.5% |
| Mixed round robin | 8 MiB | 89 hits; CPU −23%, allocation −21%, charged peak 3.11 MB |
| One pass over seven unique roots | all | 0 hits; no reason to retain metadata past its use |

The initial “skewed” trace is actually one-hot because its fallback index is pinned by modular arithmetic; report it as one-hot. Smaller-hit tiers may skip little parse cost. Weighted offline replay at 2 MiB got 70 mixed hits versus LRU's zero, suggesting that accounting for useful work matters; these are not measured policy wins. [LR411](../LR411/PLAN.md) will measure such admission natively, including corrected skew, scan-and-return and shifts. No production cache or default recommended at this point.
