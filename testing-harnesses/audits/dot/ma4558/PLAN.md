# MA4558: skip discarded span geometry for complete remote chunks
In prefetchRemote, the current initializer looks up and authenticates
span geometry before deciding the chunk is complete, then discards it.
Evaluate partial-first ordering while retaining the identical whole/edge
ranges, authentication when serving, and fallback. Prove with recorded
prefetch range sequence, cold/warm local work counts and exact signed
bytes on the MA4552 holdout, normal/race and both Linux builds.

Hold this run by default. Historical MA2358/2362/2365 isolated this
same mechanism, including unchanged bytes/GETs in 6,912 signed reads,
and MA2370 supplied the clean patch on its earlier pin. The current
owner still has the original initializer, but that is a carry-forward
opportunity, not a new result. Requalify only when composing a selected
current-owner bundle; preserve the current harness without repeating it.
