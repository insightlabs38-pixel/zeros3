# MA3089 · Lean history tracking on successfully published groups

All 37,000 submitted members across the two candidates and two controls
matched the stock statuses and current/retained bodies after reopen.
Only the intentional conditional rejections were allowed in this run.

| Lane | Lean allocated bytes, vs stock | Lean allocations, vs stock |
|---|---:|---:|
| New keys | 0.989× | 0.902× |
| Distinct short keys with history | 0.991× | 0.935× |
| Distinct long keys with history | 0.916× | 0.929× |
| Repeated long key with history | 0.915× | 0.929× |

Every pair allocated less with lean state. CPU timing moved on the
unchanged control too, so no general latency or throughput claim.
Guard-only saved less on history-heavy lanes. Keep lean as a
candidate, pending a held-out applied comparison; the earlier rejected
workload is not counted here. MA3101 tests the additional typed-digest
opportunity separately.
