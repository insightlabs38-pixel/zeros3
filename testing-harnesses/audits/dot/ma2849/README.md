# MA2849: descriptor column pays in an append microbenchmark

Native pack-state append with actual locator rows and a mixture of
new and duplicate pack IDs preserved exact membership. Each shaped
trial made 256 attempts and added 196 descriptors. Six of six pairs
favored the column in both lanes: CPU was 0.181× at 4,096 descriptors
and 0.197× at 65,536. Allocated bytes increased about 6%. This is
in-memory publication planning, not disk proof, signed PUT or fsync
latency. [Summary](raw/summary.json).

**Do not adopt the initial derivative.** The basic sibling and
replacement tests passed, but subsequent code review found a distinct
sibling case: a retirement-only successor clips its pack slice yet
can inherit a side-column slice with spare capacity. Its ownership
claim is independent of the older snapshot. [MA2851](../ma2851/PLAN.md)
adds the missing lifetime guard and regression control.
[MA2850](../ma2850/PLAN.md) is only a separate serial physical price.
