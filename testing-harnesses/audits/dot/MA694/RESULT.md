# MA694: invalidate a packed key only when a newer loose write actually succeeds

All four native histories passed in matched loose/packed cells (eight), including scoped pass, normal history prune with close/reopen, actual complete Optimize plan vs cache-disabled control and exact retained/final key digests. Every repeat returned a fully warm plan with zero option misses and zero writes. Scope never retired old packed membership. Complete packed retirement converged on the next full pass with zero more removals. Whole current objects and deep store verification remained exact.

Vue closure-read warm reuse returned to eight hits and zero misses, instead of MA693's four/four plus a 2,464-byte rewrite. The shadowing issue is not confined to R: the successful exact-key writes also replaced E estimates in every family. See `raw/compare.tsv` for counts. The diagnostic callback precedes no durable publication: it runs only after native rename returns success. This does **not** prove native single-copy compaction, durability against process loss, or multi-process visibility of supersession.

Use LR354 to price leaving the existing mutable records loose and MA695 to test that choice in the real flow. Keeping R loose avoids one aggregate hot overwrite almost for free. E is mutable too, but exclusion costs real capacity. No production default change.
