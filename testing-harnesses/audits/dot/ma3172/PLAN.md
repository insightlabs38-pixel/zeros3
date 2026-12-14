# MA3172 · Applied gate for the protected-row prune planner

MA3154 compared 324 exact plans on actual curl release histories. Before
sealing the change, apply the stock and candidate plans to independent
stores built from the same put sequence and persisted namespace layout. Require identical
removal IDs between planners on each store, equal journal frame/report counts, snapshot-pinned old manifests,
and every retained version on reopen. Run the original crash-boundary and
GC pin tests (normal/race), plus arm64 and amd64 builds. Do not skip a
known error, modify the owner branches, or claim reclaimed bytes for
a plan-only result. Keep candidate scoped to one planner.
