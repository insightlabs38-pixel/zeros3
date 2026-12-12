# MA1954: Exact bounded region ranking trims temporary memory

Compared uint32 posting spans, a fast scan of short buckets, and a
bounded heap for top candidates, separately and together.
The ranking oracle checks complete ordered candidates, coverage,
bitsets, original share vectors and tie rules. Four rotated repeats,
96 targets per trace; data features are native and traces have
both neighborhood locality and an extra shared-region control.

| Trace | Stock alloc MB | Heap only | All three | Stock / all CPU ms |
|---|---:|---:|---:|---:|
| SSA locality | 1.90 | 1.52 | 1.35 | 7.46 / 7.42 |
| SSA shared-region control | 2.01 | 1.60 | 1.41 | 8.68 / 8.29 |
| net/http locality | 2.44 | 1.92 | 1.57 | 17.65 / 17.91 |
| net/http shared-region control | 2.56 | 2.03 | 1.68 | 20.13 / 20.12 |

Combined allocation is 29–36% lower, but CPU does not consistently
improve; compact spans and extra short search are not selected.
Heap-only reduced allocations on every trace. Retain that
isolated lead for a simpler bounded selector rather than stack
all three changes.
