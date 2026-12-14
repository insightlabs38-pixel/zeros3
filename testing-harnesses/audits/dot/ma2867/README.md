# MA2867 — High descriptor count is useful even when physical coverage is low

Only 128 of 4,096 actual immutable V2 packs were covered. In the single
run control the gate did not activate, and allocations were identical.
When those same 128 packs spanned 32 actual persisted runs, there were
4,096 real descriptors, so the gate activated without actual dense
physical coverage. It returned the same original pack order, exact
4,096 record lookups, level paths, binding ordinals and uncovered list.

The split-run case retained 0.684× CPU / 0.837× allocation on cached
identities and 0.624× CPU / 0.847× allocation on fresh identities,
winning all seven pairs in both modes. This supports descriptor count
as a cost screen even under overlapping levels. It never establishes
physical coverage and these are bind-only measurements.
