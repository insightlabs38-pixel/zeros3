# MA558: default region rank needs less CPU on both real member families

**Exact native kernel, broader gate pending.** Native ordered rank and weighted coverage, full bitsets, and inputs match the independent pre-change rank copy. Real source release members and actual compressed archive controls; 122,976 timed exact rank calls across six mirrored subprocesses plus complete direct bitset comparisons. Model share sensitivity includes deterministic nonuniform weights but not measured physical ownership.

| Corpus | CPU/op median stock → hybrid | Allocations/op | Allocated bytes/op |
|---|---:|---:|---:|
| curl members | 38.2 → 30.9 µs | 37 → 26 | 9,447 → 9,449 |
| Lua members | 54.4 → 33.9 µs | 35 → 19 | 12,193 → 12,178 |
| compressed whole releases | 214 → 223 µs | 7 → 7 | 142,328 → 142,328 |

Member CPU mirrors vs alias are 0.74–0.80× curl and 0.53–0.63× Lua. Whole fallback was slower in one mirror (roughly 1.22× corrected) and favorable in the other; repeat pinned before making a broad claim. Memory traffic changes by reducing allocation count, not measured total B. [Summary](summary.tsv), [raw](receipts.log.gz.b64). MA563 uses actual default region solver and exact plan outputs; do not extrapolate rank percentages across full optimization.
