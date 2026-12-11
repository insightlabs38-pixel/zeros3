# MA1673 | Scratch reduces allocation in binary and legacy JSON LIST

Use the MA1671 request-local read scratch only for the listing timestamp. DF77/78, 420 live objects per fixture, mixed short and wide manifests; legacy also has one actual manifest above the inline cutoff (419 packed of 420). Both manifest formats are confirmed from stored bytes. No change to fallback, lookup order or digest checks.

| Format | Allocated B/request, stock → scratch | Median CPU/request | Median wall/request |
|---|---:|---:|---:|
| Compact binary | 582,427 → 420,914 | 1.40 → 1.15 ms | 1.07 → 0.95 ms |
| Legacy JSON | 1,347,987 → 790,770 | 4.64 → 4.14 ms | 4.12 → 3.77 ms |

All 504 full signed XML responses are byte-identical. Allocation drops about 28% and 41%, respectively, on these packed-rich holdouts. Timing is warm and fixture-specific; the request-local allocation change is the robust finding. MA1674 qualifies the standalone and MA1675 checks a strictly capped bundled variant separately.
