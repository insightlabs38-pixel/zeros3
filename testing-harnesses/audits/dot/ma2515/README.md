# MA2515: qualify exact namespace-window membership reuse

The previous-window filter allocates a new list and membership set only
when it encounters a hit. The successful transfer returns the exact
immutable membership that the planner already needed, rather than building
an identical map again. If transfer fails it returns no new membership as
before. Commit errors still return the completed transfer membership to
the existing fallback. No change to signing, protocol, sender order or
destination install semantics.

Result: real signed native windows matched the test's independently
filtered memberships and all 24 objects restored exactly in each of
disjoint, one-overlap, full-overlap and warm-destination lanes.
Expected second-window transfers were 12, 11, 0 and 0. Old overlap and
four shared-failure fallback cases also passed. Three focused and two
race groups completed. MA2513 is the isolated allocations and time
evidence; this native receipt is behavioral, not a benchmark or a
default decision.
