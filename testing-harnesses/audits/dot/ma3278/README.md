# MA3278: Detached part arenas avoid per-session clone churn

The trial walks the actual upload maps under the store mutex, but
keeps only copied identity strings and immutable part pointers in
a private per-scan arena. Empty sessions don't enter the mark view.
Ordering still uses the original numeric part keys and observed
upload order. Sorting, SHA validation and callbacks happen outside
the mutex. The write epoch, session inventory, expiry and format
remain unchanged.

| 65,536 added sessions | Compact incumbent / detached / compact incumbent allocation |
| --- | ---: |
| Empty | 15.29 MB / 69 KB / 15.29 MB |
| One in seven populated | 17.38 MB / 4.28 MB / 17.38 MB |
| All populated | 29.97 MB / 31.97 MB / 29.96 MB |

Dense allocations fell from about 655k objects to 197k but grew
6.7% in bytes; 65k dense method medians were 61.3 / 52.9 / 63.6 ms
without writer pressure. The candidate retained the sparse win and
preserved all four malformed diagnostic order comparisons, exact
six-root observation order, 66 visible sessions and first-part promotion
under normal and race. A separate physical expiry check also passed
with the unchanged epoch path.

Hold as an experiment. [MA3285](../ma3285/PLAN.md) prices exact-size
arena reservation, and [LR891](../lr891/PLAN.md) independently checks
the signed durable lifecycle and a capture/read-write cut. A quieter
allocation profile is not evidence about writer p95.
