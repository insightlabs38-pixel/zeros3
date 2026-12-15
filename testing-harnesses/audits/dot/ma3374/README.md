# MA3374: dense backoff sacrifices mixed-row gains

Exact normal/race on real published pages. For each no-keep
shape, median µs and per-plan allocated bytes:

| Age region | Stock µs | One pass µs | Density guard µs | One pass / guarded allocation |
|---|---:|---:|---:|---:|
| None | 391 | 74 | 76 | 496 / 496 B |
| All entries old | 377 | 372 | 372 | 779,920 / 781,344 B |
| 75% clustered fully old | 373 | 318 | 358 | 582,928 / 614,968 B |
| 75% interleaved fully old | 370 | 324 | 355 | 582,928 / 693,664 B |

The guard suppressed 178/192 all-old checks, but did not
improve their time in this repeat. The earlier MA3373
all-old slowdown did not replicate. Suppressing checks
lost allocation/elapsed benefit where dense and young rows
interleave. Clip/keep controls and every plan still matched.

Do not add the per-plan guard. [MA3376](../ma3376/PLAN.md)
instead qualifies single-pass materialization, reusing shared
typed field decoders and retaining original fallback.
