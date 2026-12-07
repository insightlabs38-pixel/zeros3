# MA299: when a native tiered read uses one cache page

**MEASURED OCCURRENCE, no new engine policy.** MA298 helps one cached page. Test whether actual reads that survive the upper object/chunk caches reach that geometry. Native stored data is offloaded, durable bytes and every requested range are verified, and the inner remote GETs are signed against a local ZeroS3 backend. Fixtures are generated version histories resulting in four live keys per store, at 1.2 and 2.4 MB logical object sizes.

| Requested logical range, both stores | Single / all cache calls after upper-cache purge | Single / all calls on repeat |
|---|---:|---:|
| 4 KiB | 48 / 68 (71%) | 0 / 45 |
| 16 KiB | 16 / 78 (21%) | 1 / 44 |
| 64 KiB | 12 / 104 (12%) | 0 / 55 |
| Whole object | 0 / 31 | 0 / 11 |

Initial front-cache purge does not empty each backend page cache. Repeats traverse the same logical queries and may skip work in an upper cache. Counts describe internal fetch/prefetch circumstances after representation selection, not the rate of external signed requests served by a single page. Backend GET calls and page hits are counted separately. Remote read direction is read-only within the fixture.

The 320 KB initial test did not offload payload, so it is preserved as a fixture limitation, not folded into the table. A first pilot reused range offsets and obscured page calls. The final panel uses eight deterministic offsets per key and geom (two full-object rounds), purges front caches per geometry, and checks every returned byte. No throughput extrapolation, no cache policy default. [Reproduction](REPRODUCE.md).
