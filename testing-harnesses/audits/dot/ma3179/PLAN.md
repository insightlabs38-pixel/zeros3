# MA3179 · Signed restore session lookup timing holdout

MA3175 measured a large heap reduction in four actual sessions, but
the packed-ID run's signed reads took 539 ms where the two stock runs
took 71–77 ms. Do not explain the timing away. Repeat in fresh processes
with all six permutations of stock, compact and identical-control;
collect process CPU, GC cycles and pause nanoseconds over the same
signed segment. Use full warmed sessions and the previous exact
fresh-response oracle. Raise no memory or session limit, do not change
serialization, and repeatedly prove every response. Report paired
candidate-vs-stock and candidate-vs-control, whether it helps held
heap, and whether a stable timing/CPU penalty remains.
