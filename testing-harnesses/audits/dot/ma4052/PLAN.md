# MA4052: avoid allocating CLR token membership lists

MA4028 observed roughly 246,000 allocations (5.5–5.8 MB)
at repCLSetTables per real Roslyn replay. Keep the ordered lists
for class construction, but test static table-membership masks
for RowOf/ValOf token validation. Preserve zero/null handling,
specified-table and coded paths, 24-bit bounds, and every
publicly serialized value. Sweep all 256 set and table numbers
plus boundary rows, then rotate exact actual Roslyn MGS1 rebuild
and byte-for-byte encoder tests. Completely independent of
MA4048 and its class-index ownership/sorting changes.
