# MA3590: detach wide completion validation, not early errors
Exact immutable pointer capture and stock error order across
threshold/candidate fixtures. Forced candidate completion
worked through real signed replacement, GET/HEAD/range and
concurrent replacement tests, ordinary and race. Method timing
is not signed throughput or foreground p95.

Median microseconds per method (two stocks -> detached):
- 512 good: lock 20.57 / 25.80 -> 4.37, elapsed roughly 21/26 -> 15.
- 2,048 good: lock 99.71 / 95.84 -> 25.06, elapsed 100/96 -> 76.
- 10,000 good: lock 574 / 546 -> 128, elapsed 574/546 -> 381.
- Bad first at 10,000: lock 19.44 / 26.42 -> 139.22.
Preserve the unpatched policy until MA3594 cheaply rejects
early mismatches while retaining the held-lock improvement.
LR931 independently verifies the finite error-order logic.
