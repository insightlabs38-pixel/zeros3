# MA3370: weighted miss control helps early-expired rows, held

Ordinary/race plans matched across nine published history
workloads. Median µs with eight samples per arm:

| Expiration shape | Stock | Late-miss guard | Weighted |
|---|---:|---:|---:|
| Young/tie | 383 | 90 | 78 |
| First old | 261 | 246 | 227 |
| Last old | 296 | 307 | 298 |
| Alternating late | 215 | 228 | 185 |
| Alternating early | 241 | 159 | 180 |
| 75% dispersed late | 223 | 226 | 275 |

Early-old proofs dropped 192→22; all-late remained 14.
Young rows kept the zero-materialization benefit. Both
guards attempted 39 proofs in the 75%-late case, so large
timing variation there is not a demonstrated policy effect.
Across all inputs there is no robust default. Preserve this
as a measured lab. [MA3372](../ma3372/PLAN.md) instead tests
avoiding the second decode through single-pass selection.
