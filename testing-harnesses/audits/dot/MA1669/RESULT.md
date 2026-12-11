# MA1669 | Bound experimental timestamp parallelism to one extra worker

Warm signed LIST on real sealed packs at DF77/78. For pages with at least 128 rows, resolve the timestamps in two ordered halves with one process-wide extra worker and private handle ownership. Preserve XML order and select the earliest row error. This is not a proposed default without concurrency controls.

| Workload | Median per-request wall, serial → one extra worker | Process CPU/request | Allocated B/request |
|---|---:|---:|---:|
| Plain 1,000 entries | 1.61 → 1.28 ms | 1.88 → 2.00 ms | 1,141,451 → 1,166,462 |
| Prefix 512 entries | 0.82 → 0.73 ms | 0.99 → 1.14 ms | 595,767 → 609,593 |

All 2,016 timed signed responses match their baseline bytes; small and delimiter gates do not invoke the extra worker. A single requester can shorten its own warm wait by using extra CPU. MA1672 measures whether synchronized parallel listings and unrelated signed GETs still benefit under pressure. No production patch yet.
