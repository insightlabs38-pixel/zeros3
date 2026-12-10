# MA771: Owned decoded row storage — qualified

Exact MA764 add-on on DF63. One bounded initial key arena per page and one object slab per leaf. The uncopied raw page is not retained; full-capacity slices are limited to each row. Arena growth keeps earlier keys alive, not aliased with later writes. No cache/lifetime extension across pages, and path/validation rules and bytes on disk are unchanged.

| Native consumer | CPU | Allocated bytes | Allocation count |
|---|---:|---:|---:|
| Paged snapshot scan | 0.888 | 1.000 | 0.594 |
| Exact checkpoint archive verification | 0.874 | 0.988 | 0.425 |

Nine interleaved rounds with automatic GC off. Allocation-count gains in 9/9; CPU gains directionally in 9/9 and 8/9 respectively. No retained-heap or service latency claim. The key arena alone also reduced allocation count (0.731 / 0.619); the object slab alone missed the previous MA769 gate. Legacy scan control for the slab was neutral; the key arena is not invoked for a legacy-format descriptor.

Seven focused race tests passed, including growth/ownership with long keys, exact archive/checkpoint parity, portable/index golden cases, randomized page sweep and producer identity. Standalone patch reapplication reproduced the qualified source byte-for-byte: `2768cd52f52df84aa89ef714e061ab234bbf0e696551f9df88fdc86b359c21b6`. Test files here are copy-in artifacts (rename .go.txt to .go).
