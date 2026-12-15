# MA3644: clean checkpointed archive prune projection
Whole/prefix plans read the existing pinned merged history
view directly. Decode mandatory on-disk fields, construct
only selected receipt facts, and preserve full typed
fallback for overlay, sequence wrap and single-key queries.
Any row error abandons the plan as before. No row format,
retention rule, apply or journal behavior changes.

Ten ordinary and nine runtime race groups, both Linux
architectures and exact producer/forward/inverse.
Actual 384-key archive checkpoint plus fresh overlay:
scope/count/ordered facts match independent old snapshot
oracle; journal unchanged by read-only planning. Existing
replay, cutover and snapshot retention checks pass.
See MA3630 for whole-plan history pricing and prior MA3624
for dense-by-date method counterevidence.
