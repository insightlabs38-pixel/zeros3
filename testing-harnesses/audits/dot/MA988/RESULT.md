# MA988: smaller inner read counts are not a reliable whole-constructor win

36 fresh-process trials on the actual reachable routes, with six orders per arm and identical A/A. Scope starts after input staging and ends before complete output proof. All original bytes and native representation IDs agree within each route. Ratios are against baseline A.

| Route | SQLite page source calls | CPU B/A | CPU window | Wall B/A | Wall window | Alloc B/A | Alloc window |
|---|---:|---:|---:|---:|---:|---:|---:|
| explicit-tar-file | 5214 → 82 | 0.869 | 0.853 | 0.920 | 0.906 | 1.000 | 0.998 |
| manifest-gzip-tar | 5214 → 82 | 1.023 | 0.947 | 1.022 | 0.917 | 0.992 | 0.989 |

In explicit TAR construction, the observed candidate CPU advantage is almost the same as a second unchanged process. The gzip path suggests a smaller favorable median, but does not win consistently, and the gain is within the variation of its A/A run. No total-construction speedup claim or clean default patch. Preserve MA987's file-only path as a reproducible lower-level option, not an applied change.
