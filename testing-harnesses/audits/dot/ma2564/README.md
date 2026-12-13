# MA2564: load first-chunk locations only when groups need ordering

The whole Verify planner eagerly builds a slice of full physical
locator rows, even though only pack ordinal and offset are used
and a single connected group does not need to be sorted. Freeze the
same pack snapshot up front; in multi-group plans query each member
exactly once while finding each group's minimum position. Preserve
loose-first behavior (zero position), ties by root ordinal, reference
order, rereads, budget and every output plan field. Keep the positional
test wrapper so the same exact method fixtures can compare plans.

Measure actual signed/local whole proof separately from the planner.
First qualify against native packed and loose groups as well as
one-group history aliases; account for savings as allocation and
lookup counts without claiming physical reads saved.

At the 64 MiB plan budget, the 2,048-alias single-group controls
needed zero locator lookups after the pack snapshot and saved exactly
49,152 B (1.816→1.767 MB median planner allocation). The smaller
native mixed group cases saved only 288 B; median planner times in
that lane were 25.6 μs stock and 27.1 μs candidate. Every modeled
plan field remained identical on both physical layouts and all
three budgets. Treat the wide-group result as a planner allocation
benefit, not an end-to-end speedup or an unconditional default.

Four focused groups and two targeted race groups passed, including
the stock logical and late-damage evidence. Keep the code separate
from the sealed Verify bundle; a later candidate can use one lazy
bulk locator table only when comparison actually needs it, without
an indirect call for small multi-group plans.
