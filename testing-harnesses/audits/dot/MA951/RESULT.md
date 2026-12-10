# MA951: resolve ZIP typed-cache undercount on a real signed route

Eighteen DEFLATE-heavy roots with distinct comments share their canonical body, as do two small peer roots separately. The incumbent charges raw bytes and skeletons but misses the shared backing table and all DEFLATE unit headers. The experimental estimator charges the actual Go slice capacities. All 2,000 signed ranges returned exact bytes through the native ZIP route.

| Cache budget | Retained ZIP roots | Measured ZIP backing capacities | Charged ZIP bytes | Small peer p95, paired ratio |
|---|---:|---:|---:|---:|
| 2 MiB | 20 → 18 | 2,299,488 → 2,044,448 | 123,078 → 2,044,448 | 0.838 (0.286–2.095) |
| 4 MiB | 20 → 20 | 2,299,488 → 2,299,488 | 123,078 → 2,299,488 | 0.916 (0.447–1.449) |

The 2 MiB test kept about 2.30 MB of ZIP backing capacities in the incumbent despite charging only 123 KB for those roots. The adjustment brought the observed backing plus separately charged cache entries below the budget. At 4 MiB it kept the same twenty ZIP roots. Small peer timings were noisy and are not a speedup claim; larger test tenants should independently qualify the capacity correction. Accounting is not process RSS or precise allocator overhead.
