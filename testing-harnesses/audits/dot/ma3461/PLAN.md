# MA3461: bound the end-to-end value of candidate ranking
Take the sealed MA3454 implementation and compare it to the exact
unmodified DF104/105 ranker in one native executable. Use actual
related source versions from pinned curl and CMake releases as live
objects with independent keys, plan deltas without applying them, and
keep the same signed byte fixture and object roster between arms.
Record how often a sufficiently broad score list is reached, exact
chosen plans/base IDs/accounting, whole dry delta-plan CPU/wall and
allocated bytes. No aggregate optimizer claim if encoded planning
dwarfs ranking or the broad-list path seldom runs.
