# MA3367: age-only proof is useful but can repeat late decode

On real published namespaces with 192 keys and 960 history
rows each, ordinary/race plans exactly matched ties, clock
disorder, and early/late expirations. This is an isolated lab
arm on top of the qualified ordered planner.

| Age shape | Stock median µs (first / last) | Proof (first / second) | Stock → proof allocation |
|---|---:|---:|---:|
| All young or exactly cutoff | 215 / 235 | 84 / 101 | 341,488 → 496 B |
| First row expired | 246 / 223 | 241 / 238 | 394,512 B unchanged |
| Last row expired | 251 / 220 | 281 / 289 | 394,512 B unchanged |
| 25% of keys, last row expired | 218 / 224 | 154 / 145 | 354,448 → 98,704 B |

Always keep the old decoder for any expired or uncertain row.
The all-late case costs enough that the eager proof is **held**.
[MA3369](../ma3369/PLAN.md) tests bounding repeated late
failures and restoring attempts when the workload changes.
