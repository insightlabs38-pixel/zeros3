# MA2066: isolate frame bookkeeping inside one planner binary

Same pinned engine and release-based stores as MA2058. In one executable,
run current (0), all bookkeeping (15), everything except precounted copy
slice (7), and only precount when at least eight ops (23). The prototype has
an extra short header construction when capacity reservation is on, so it
screens the mechanisms, rather than replacing MA2058's direct patch test.
Five rotated replicates of each across two policies and families.
All 80 builds matched the stock canonical option digest and encoder counts.

| Case | All CPU | No copy count CPU | Count ≥8 CPU | All alloc |
|---|---:|---:|---:|---:|
| curl incumbent | 0.982 | 1.083 | 1.137 | 0.970 |
| nginx incumbent | 0.949 | 0.717 | 0.732 | 0.980 |
| curl alternate layout | 1.036 | 1.010 | 0.991 | 0.960 |
| nginx alternate layout | 1.033 | 1.055 | 1.015 | 0.965 |

Paired CPU medians, not firm speedups: individual ratios swung widely.
MA2058's nginx incumbent regression did not repeat for all bookkeeping
inside the same binary (2 losses, 3 wins); the short-frame threshold
did not fix all lanes. Allocation savings did repeat with the full copy
precount, while removing it left allocation nearly flat. Do not promote
a blanket planner speedup, nor assign the earlier slowdown to the small
copy loop based on these measurements. Prefer the independently qualified
dictionary improvements if optional dictionary paths are the target.
