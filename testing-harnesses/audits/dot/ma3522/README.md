# MA3522: no-index scan release crossover
Six balanced normal repeats, two independent stock references
and detached wide scan. Each fixed cohort has 64 signed HEAD and
eight durable empty DELETE operations. Smaller race cohorts
confirmed results. Registry input is synthetic, now distributed
over 512 foreign bucket names rather than one.

At 32,768 uploads, median HEAD p95 1.21/0.97 -> 0.72 ms,
lower than both stock copies 5/6. DELETE p95 0.96/0.82 -> 0.72 ms
and wall 5.84/5.68 -> 5.35 ms, lower than both 4/6 each.
At 16,384, all three timings beat both stock arms only 2/6;
retain the incumbent at that size. No peak or real-workload claim.

MA3518 provides the separately controlled mutation-order cut,
and 65,536 holdout. MA3524 qualifies a conservative 32,768
guard with actual signed threshold edges, competing live create
and reopen, preserving commitMu throughout. No membership index.
