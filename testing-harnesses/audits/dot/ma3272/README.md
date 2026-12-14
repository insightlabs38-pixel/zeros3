# MA3272: All-flat body proof orders don't need a graph

On the exact DF97/98 owner, a trial first checks for any declared
base. If none exists it returns the original job order; every
declaration, including an out-of-scope or missing base, retains the
owner's graph. Normal and race lanes matched 20 exact orders plus
the owner's multi-base and cyclic references.

| Flat jobs | Stock planner allocation | Trial allocation |
| ---: | ---: | ---: |
| 1,024 | 143,056 B | 8,192 B |
| 65,536 | 8,983,680 B | 524,288 B |
| 262,144 | 35,934,976 B | 2,097,152 B |

The 262k flat planner median was 5.92 ms vs 83.43 and 91.62 ms
for identical-stock arms. At the same size the worst guard miss
(last record declares a base) used stock allocations and the
77.40 ms median was inside stock-arm medians 76.80–84.35 ms.
Layered graph allocations were unchanged. These are planner-only
results, not maintenance wall time or RSS. [MA3276](../ma3276/PLAN.md)
folds the guard into the existing load loop and skips the order array;
[MA3277](../ma3277/PLAN.md) independently prices compact scheduling
for runs with actual dependencies.
