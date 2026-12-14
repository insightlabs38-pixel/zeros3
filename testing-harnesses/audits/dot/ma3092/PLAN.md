# MA3092 · Publication segment record roster bound

The DF94 publication path grows a flattened record roster and then
copies it into a second slice to append the commit unit. Test exact
pre-sizing with one trailing slot, separately from ownership-aware
append that only avoids the second allocation when spare capacity
already exists. Use the literal native segRecord type and independent
aliases/order checks. Compare single/delete-only, ordinary small
groups, larger groups and sparse mixed selections, on the same
Go call shape with stock A/A.

This isolates record descriptors, not payload bytes, the segment
write, durability ordering, or whole PUT latency. Preserve the
native durability path; require a separate qualified engine patch
if the descriptor allocation case is worth pursuing.
