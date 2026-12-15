# MA3454: sealed exact optimizer ranking with local posting reuse
Standalone alternative to MA3439 and MA3449 on DF104/105 owner
`b82b981af56f90bbc8201e3eb055948b738b2ffa`. Uses the exact
small-budget rank, capped score capacity and fixed local posting
views only for sketches up to 16. Wider sketches retain ordinary
lookups. No scores, candidates, tie order, encoding, retention rule,
indexed fallback or format changes.

Nine ordinary/eight runtime race groups passed: 4,608 exact total
sort comparisons across small/wide sketches, actual optimizer
application/revert, alias/older/index scope and cache refusal.
Both Linux artifact hashes and exact forward/inverse passed.
[MA3450](../ma3450/README.md) is the separate curl/CMake rank-call
timing holdout, not a claim about full optimizer time.
