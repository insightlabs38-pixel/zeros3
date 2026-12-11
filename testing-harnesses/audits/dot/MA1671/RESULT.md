# MA1671 | Request-local packed-record scratch saves LIST allocation

Warm signed LIST on DF77/78 sealed packs. Only synchronous timestamp extraction opts in to borrowing a request-local scratch buffer for records up to 64 KiB. Each object is read and verified exactly as before. No returned timestamp aliases byte scratch; cached manifests and unrelated reads are unchanged. Gate at 16 results; small and delimiter requests remain untouched.

| Workload | Allocated B/request, stock → scratch | Allocations/request | Median wall |
|---|---:|---:|---:|
| Plain 1,000 results | 1,141,449 → 1,029,511 | 6,155 → 5,155 | 1.57 → 1.54 ms |
| Prefix 512 results | 595,782 → 538,509 | 3,237 → 2,726 | 0.79 → 0.77 ms |

All 2,016 signed XML responses are byte-identical. This is about 10% fewer allocated bytes on inline compact manifests in this fixture, not a broad speedup. MA1673 prices restored default/legacy routes with long chunk lists and a separate-manifest fallback.
