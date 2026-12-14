# MA3200 · Route the planner's presence hints as well as cache reads

MA3199 matched the entire final graph and showed normal cache hits,
yet was drastically slower. The optimizer independently checks
loose files before building base indexes and speculative programs:
the D shortlist probe and P pair probe never see a packed hit.
Compare the same full shadow with those two presence hints routed
and unrouted, against loose files, in one balanced native run.
Count warm-pass base jobs as well as hit totals and exact graph
digests. Presence is advisory; normal getter CRC and identity
checks remain mandatory. No default format or production mutation.
