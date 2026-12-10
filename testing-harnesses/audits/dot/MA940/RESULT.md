# MA940: Git inflater reuse holds up in complete native construction
Separate pristine DF64 and exact MA939 Linux binaries, five alternating process pairs, 40 native Git constructors. Each used a fresh fixture store; baseline and changed emitted identical native representation IDs, then reconstructed the complete original bytes. CPU, wall, GC and allocations are for native construction itself, including component staging and the constructor's replay proof. Setup PUT and the independent final validation are outside the timer. Not upload throughput or RSS.

| Archive | Paired CPU | Paired wall | Allocated bytes | CPU wins / 5 |
|----|----:|----:|----:|----:|
| curl level 1, 7.42 MB | .563 | .578 | .196 | 5 |
| nginx level 9, 1.39 MB | .833 | .889 | .384 | 4 |
| jq level 1, 1.59 MB | .784 | .878 | .385 | 4 |
| SHA-256 OFS small control | .511 | .506 | .400 | 5 |

Curl median constructor allocations fell from about 1.01 GB to 199 MB and GC counts from 89 to 14. The small SHA-256 case is only milliseconds; don't use it as a general throughput estimate. These end-to-end results isolate verified inflater reuse; they do not include Git replay MA931, read windows, metadata assembly or table changes.
