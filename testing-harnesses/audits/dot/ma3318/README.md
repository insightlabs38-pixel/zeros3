# MA3318: A no-op prune need not copy the full survivor list

For 180,000 retained versions, late survivor allocation changes
1,441,856 B→64 B when none of the requested IDs exists. This
matches the 8,000-row outcome (65,600 B→64 B); no default from
the allocation gain alone. Keep original capacity for changes
that actually remove rows: the smaller layout retained just
46,080 pointers after dense retirement instead of 180,000, but
on a sparse case grew to 225,280 (1.8 MB more allocation).
Across dense and repeated-key cases, timing did not consistently
favor it and allocation savings were smaller overall.

All 96 samples checked exact membership, mutable pending key
overlap and the previously published immutable slice. The native
checkpoint and reopen path passed normal/race. The synthetic 180k
fixture prices the planner, not an ext4 timing claim.
[MA3326](../ma3326/PLAN.md) separately reduces the referenced-digest
set built for small real removal frames rather than changing capacity.

[Normal](raw/focus.log) · [Race](raw/race.log)
