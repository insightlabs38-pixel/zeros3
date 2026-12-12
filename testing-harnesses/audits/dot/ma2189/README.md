# MA2189: Exact fast paths for hot remote index LRU hits

An already-most-recent entry can be returned without searching or shifting the order slice. An exactly second-most-recent hit can swap with the last entry. All other hits retain the old move-to-end logic, and eviction policy remains the same. Seven repeated synthetic cache-hit probes check pointer identity for each hit, the exact terminal order, and unchanged charged bytes.

| Cached pack count | MRU-only wall, MRU skip | Alternating wall, both shortcuts | Uniform wall, both shortcuts |
| ---: | ---: | ---: | ---: |
| 16 | 0.456× | 0.562× | 1.054× |
| 128 | 0.134× | 0.190× | 1.057× |
| 1,024 | 0.036× | 0.045× | 0.992× |

These are a mutex-protected metadata cache hit loop with seeded indexes, not HTTP or storage throughput. The single MRU check is essentially flat in uniform 16/128/1,024 controls; the extra near-hit branch can cost ~5% on moderate uniform indexes in this test. Measure the actual frequency of these hits over signed range reads before selecting a production variant.
