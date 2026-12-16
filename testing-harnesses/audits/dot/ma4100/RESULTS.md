# MA4100: lazy residual demotion holds on mixed histories

Exact full plans and unchanged dry-run journal, exact body/frame bytes
at 300 KiB and 2 MiB, and parity across 384 operation programs
(including 215 actual demotions). All six markers passed both ordinary
and race. Four ordinary rotations, one race behavior control.

| Planner fixture | Stock median ms / MB allocated | Lazy full reserve | Lazy bounded | Bounded + no disabled trial |
|---|---:|---:|---:|---:|
| Tensor | 1,731 / 1,015.70 | 1,624 / 945.07 | 1,563 / 946.18 | 1,300 / 946.80 |
| Mixed | 340 / 143.61 | 376 / 142.97 | 365 / 143.74 | 450 / 143.22 |
| Mixed, demotion disabled | 417 / 143.53 | 341 / 141.08 | 310 / 140.56 | 335 / 142.84 |

Tensor combined won 4/4 paired elapsed trials, ordinary mixed 0/4.
The mixed timing is noisy, with near-identical allocation totals.
Unused call elision is conflated with the lazy implementation, so
these results cannot assign speed to it. Hold the experimental bundle.
The follow-up isolates the disabled call, retains the existing enabled
implementation and compares a clean patch against immutable stock.
