# MA1944: Explicit borrowed output keeps the local ID array on stack

Go 1.27 escape analysis conservatively moved the standalone ID
array to heap when one branch returned the slice variable. Return
the borrowed array explicitly in that branch, and allocate/copy
independent IDs only for standalone calls. The tiny compiler
model records the escape difference independently.

| 320 probes, 40 normal runs | Stock / explicit per-feature / explicit per-target allocation MB | Stock / per-target CPU ms |
|---|---:|---:|
| Go compiler SSA | 17.83 / 0.79 / 0.09 | 33.35 / 18.47 |
| net/http | 16.22 / 0.82 / 0.13 | 32.04 / 17.76 |
| archive/compress/encoding | 16.71 / 0.81 / 0.12 | 36.61 / 17.13 |

Six rotated repetitions across five variants. Every ordered answer
matches the stock baseline. Reads, scan cap and wire layout are
unchanged. Median CPU improved 45–53% in this benchmark; the
allocation values are process counters, not resident set.
Existing private scratch without the explicit return still used
5.45–5.96 MB at target scope. No approximate merge or cache change.
