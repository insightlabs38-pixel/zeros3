# MA2821: counted buckets for cold-carry dictionary families

The trial consolidated eligibility totals into one family lookup, used
those counts to allocate exact group sizes, and stopped copying candidates
when none qualified. It preserved the residual order, first-encounter
order of qualifying families, thresholds, and the distinction between a
dictionary-less record and an absent candidate. Group values were checked
row for row against the untouched planner.

| 65,536 candidate rows | CPU ratio | Allocated bytes ratio |
|---|---:|---:|
| Four qualified groups and residual | 0.529× | 0.192× |
| No family qualifies | 0.370× | 0.088× |
| One qualified family plus many small ones | 0.596× | 0.271× |

All six pairs per workload favored counted grouping on both measures.
These are isolated native planner measurements using shaped family maps,
not full maintenance latency or disk savings. Four focused groups also
passed, including native cold/plain/raw carry replay. Qualify the clean
patch under race and measure full in-production replacement before
recommending integration. Do not bundle it with the no-copy batch trial.
[Evidence](raw/summary.json) · [paired log](raw/paired.log.gz).
