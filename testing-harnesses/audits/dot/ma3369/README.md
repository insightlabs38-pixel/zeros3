# MA3369: bound repeated late age-proof misses

Native ordinary/race plans exactly matched for all age
patterns, using published namespace pages. The per-plan
cooldown is not persisted.

| Shape | Stock median | Eager proof | Adaptive proof | Adaptive allocation |
|---|---:|---:|---:|---:|
| Young / tie | 284 µs | 77 µs | 80 µs | 496 B |
| First-old | 224 µs | 234 µs | 256 µs | 394,512 B |
| Last-old | 218 µs | 293 µs | 221 µs | 394,512 B |
| 25% clustered late-old | 241 µs | 135 µs | 128 µs | 107,584 B |
| 25% dispersed late-old | 225 µs | 132 µs | 142 µs | 98,704 B |
| Late-old→young | 224 µs | 247 µs | 209 µs | 309,344 B |

For all-late, 14 instead of 192 row proofs ran; the rest
still decoded normally. No memory penalty in all-young
against eager, but repeated early misses remain a real
negative control. Hold as an experiment; [MA3370](../ma3370/PLAN.md)
charges early misses as well. Timing is this fixture only.
