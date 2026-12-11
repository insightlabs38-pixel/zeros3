# LR535: opportunities and limits of a rewrite-budget guard

DF73/74 plus MA1625; test-only 128 KiB inline limit to create
large metadata victims. Two independently retained sets of eight
actual sealed packs; each has live and dead records under exact
reachability. Charge whole source pack bytes, as online maintenance
does. Compare density-greedy with best single fitting pack and an
exhaustive oracle over each eight-pack set at seven independent
budgets. No planner or placement policy changes.

At the two 24% budgets, a best-single guard raised projected
reclaim from 595,264 to 657,529 B (+10.5%) and 409,846 to
438,770 B (+7.1%). Elsewhere best-single did not improve
greedy. The largest remaining gap occurred in lane 1 at 60%:
1,103,445 B estimated by greedy versus 1,255,775 B by the
oracle. Exact signed survivor reads passed in both cohorts.
A single exchange improved the latter estimate to 1,252,489 B,
within 0.3% of the oracle; it matched the oracle at both 24% budgets.

These are planner estimates on real packs, not bytes reclaimed
by any hypothetical plan. A safe test of the guard must charge
staged replacement bytes against the real filesystem floor as
well as source bytes. In the tested eight-pack cases a small
oracle is feasible; it is not a generic production algorithm.
