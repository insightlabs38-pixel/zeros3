# MA3439: sealed exact small-budget optimizer ranking
Standalone DF104/105 patch on `b82b981af56f90bbc8201e3eb055948b738b2ffa`.
Retains the exact score and order-index tie-break while building
only the requested shortlist. Small score lists and larger requested
budgets retain the existing sort. No different retained base, encoding,
on-disk format, indexed fallback or object semantics.

Eight ordinary/seven runtime race groups passed, including 2,304
ordered comparisons against the unchanged total sort, real scope/
alias/older-base/publication and cache-corruption refusal. Both
Linux artifact hashes and exact forward/inverse passed. The
[real release holdout](../ma3434/README.md) measured 18–19→7.7–7.8 µs
per ranking, all 14 pairs favorable; no aggregate Optimize claim.
