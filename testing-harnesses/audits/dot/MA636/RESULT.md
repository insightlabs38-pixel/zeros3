# MA636: paid range-read effect repeated on three real release histories

Recreated adjacent curl, nginx and jq release histories on native default raw packed stores, with snapshots and exact pinned archives from LR304. The fixed-stride warm request set had 256 exact current keys per family and all measured 192-byte ranges were wholly within raw, non-span-readable first selected records. This is structural eligibility, not a directly observed cache hit ratio. Three arms, opposite arm order on CPU 0 and 8, checked 921,600 measured request bodies and range headers (plus untimed warmups). Both A/A anchors use exact MA632: candidate is the original MA635 source 7ee7b13dff71cb6ca7a05ec7c4c1e20029f3b7c70227992eabf38f54a09eb057; not its pending MA637 guard. Signed headers include Range. Same request object is used serially per case; timing is in-process ServeHTTP and test recorder, not socket latency.

| Family | 192 B allocation, either CPU | Objects per short request | Base/alias → candidate median ns CPU 0 | Base/alias → candidate CPU 8 |
|---|---:|---:|---:|---:|
| curl | 5,462 → 5,278 B (−3.37%) | 96 → 91 | 12,370/12,845 → 11,728 | 12,681/12,679 → 12,143 |
| nginx | 5,503 → 5,320 B (−3.33%) | 97 → 93 | 12,831/12,710 → 11,922 | 12,743/12,430 → 12,611 |
| jq | 5,495 → 5,303 B (−3.49%) | 96 → 92 | 12,339/11,420 → 11,235 | 11,884/11,591 → 12,008 |

Full-read allocated bytes were identical: 9,133/curl, 25,784/nginx, 14,138/jq. Full timing was noisy (curl on CPU8 +4.4% versus alias and +13.5% versus base, the two unchanged controls differ by 8.7%; not repeated on CPU0). The allocation improvement repeated on the actual signed engine handler in all six family/CPU pairs; do not generalize timing or a workload hit percentage beyond this exact warmed sample. The secondary cold duplicate-locator idea remains deferred until there is an independent attribution profile; do not merge it into the MA635/MA637 comparison.
