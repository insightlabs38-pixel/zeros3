# MA3760: remove the capacity-dependent compaction blind spot

MA3744's first ordinary run reduced repeated quiet allocation but failed
a wide-to-small roster contraction: in-place filtering could keep a
large underlying array when stale count had already fallen below the
next sweep trigger. Keep that negative result. Make excessive visible
backing capacity trigger a shrink independently of stale count; preserve
in-place filtering otherwise. Recheck the same bound, identity, cost
and both churn directions under exact ordinary/race. No default patch
or claim that a subslice's visible capacity measures hidden prefix
memory in every eviction scenario.
