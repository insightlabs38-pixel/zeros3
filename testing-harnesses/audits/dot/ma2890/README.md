# MA2890 — Direct sealed replay is exact, needs the stronger baseline

Compared no-slice, validate-then-apply reconstruction on the actual
24,000-record native grouped fixture. All winning narrow/wide
entries, older groups, per-group live bytes, extents and damage
state matched. A same-group superseding tomb control also matched;
the new group is registered after validation but before applying
the first entry, preserving subtraction from its own live count.

Versus the original unreserved reader, direct replay used 0.664×
CPU and 0.446× allocated bytes (seven of seven paired wins).
This is not an additional improvement ratio against the now
qualified MA2889 capacity reserve. [MA2894](../ma2894/PLAN.md)
compares that stronger baseline through real signed store reopen.
