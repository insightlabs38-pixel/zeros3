# MA3106 · Stream the roots of persisted history rows into the graph delta

A graph mark only needs each history row's manifest identifiers.
Use the existing checked root-only parser for immutable generation
rows, while keeping overlay entries and every ordered root hint.
Don't materialize content types, ETags, timestamps, or version IDs
that this caller never uses. Do not change what a complete row must
validate, where a damaged row fails, or when a graph is reused.

Compare stock, identical stock, and streaming after actual generation
consolidation. Verify exact full graph, representation controls,
prunes, root operation counts and at least one persisted read per
streaming mark. Any incomplete delta stays private and discarded.
