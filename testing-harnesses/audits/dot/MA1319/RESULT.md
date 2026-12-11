# MA1319: defer overlay names and borrow the ordered prune prefix

Compared MA1298, lazy key conversion, and lazy conversion plus
borrowing the immutable ordered history prefix, instead of allocating
a slice of eligible pointers. An unordered or tied history still uses
the old sort, and exact age filtering is retained. The persisted
planner remains the same. All 360 timed groups (three repeats per
group), edge controls, plans, and frame bytes matched.

| Representative case | MA1298 B | Lazy names B | Both B |
|---|---:|---:|---:|
| Live broad no-op, 4,096 keys | 131,453 | 381 | 381 |
| Live no-op, curl-name holdout | 14,781 | 493 | 493 |
| Live full selection, 4,096 keys | 5,848,050 | 5,848,050 | 5,782,514 |
| Live prefix/age, deeper histories | 87,645 | 87,645 | 81,373 |
| Reopened broad no-op, 4,096 keys | 445 | 445 | 445 |

These are median plan allocations per call, not an apply measure.
The robust benefit is no-op live planning. The borrowed prefix
saves modest selection scratch; wall results vary and support no
blanket CPU claim. Retain a standalone engine port independently of
the frame-apply candidates if the focused and race checks pass.
