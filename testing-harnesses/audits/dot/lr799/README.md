# LR799: Flat positions and compact predecessors

Sparse weighted alignment ablation: slice lists vs contiguous positions
vs contiguous positions plus compact predecessor/match fields. The reference
and both candidates emitted identical schedules across 200 cases at two
cap settings. Normal and race tests passed.

| Fixture | Slice lists | Compact | Slice → compact allocations |
|---|---:|---:|---:|
| Sparse 1,500 | 0.180 ms | 0.234 ms | 1,517 → 18 |
| Sparse 6,000 | 0.767 ms | 0.973 ms | 6,033 → 34 |
| Repeated 800 | 0.589 ms | 0.386 ms | 279 → 21 |
| Repeated 1,500 | 2.434 ms | 1.394 ms | 329 → 29 |

Medians of four in-process repetitions, not paired subprocesses. Compact
also saves 21–35% allocated bytes for repeated-digest fixtures. Flattening
alone is not an unconditional improvement, and repeated fixtures are
constructed; keep the simpler sparse solver for the real archive experiment.
