# LR1006: closure is exact without a hard staging cap, a bound otherwise

Follow-up to [LR1004](../lr1004/RESULTS.md), 2048 synthetic shared-owner
cases, exact budgeted enumeration at 4/6/8/10 roots. Reproduce
with `node lr1006/oracle.js`. No ZeroS3 measurements.

A [maximal closure](https://pubsonline.informs.org/doi/10.1287/mnsc.22.11.1268)
encodes profit for a reclaimable resource and prerequisites for all its
owners. With no staging cap, Dinic/min-cut matches brute force in every
case. With a cap, price staging at lambda and count an integer-safe upper
bound as floor((scaled relaxed optimum + lambda·cap)/16). Verify every
bound against exact budgeted enumeration. A feasible cut is only a lower
bound; sweeping penalties cannot express every non-convex option.

At ten roots relative to true total gain, feasible cuts alone retained
67%, resource bundles 96%, and the stronger result of the two 97%.
The best cut bound plus either feasible plan certified only 59/512 cases.
Across all cohorts the upper bound never fell below the actual optimum.
Do not replace simple bundle pricing with this loose relaxation. Use it
for a bound when component enumeration is infeasible, not as proof that
holding is optimal. [LR1008](../lr1008/RESULTS.md) tests exact decomposition.
