# MA3205 · Size-check the same root that the point walk proves

With the point-only context held fixed, remove the separate
size-only authority read, not the initial CDC/authority decision.
The actual freshly loaded root's recorded size must still match
before its children are examined. Dependency, component presence,
and recorded length checks stayed unchanged.

Every 18-proof round fell from 54 to 36 root loads. Allocations
fell 14.6–15.0% in all 16 grouped/legacy pairs, with both zero and
64 unrelated authority records. All 32 signed archive copy
readbacks matched; existing body-only Copy/Restore and broken
closure tests passed normally and under race. Timing was mixed,
including a severe legacy outlier; no CPU or elapsed claim.

This tested the root-read change separately from inventory removal.
[MA3209](../ma3209/PLAN.md) qualifies both in one independent engine
patch and explicitly refuses a wrong manifest length.
