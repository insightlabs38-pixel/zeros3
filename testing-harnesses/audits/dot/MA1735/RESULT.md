# MA1735 | Remove the linear touch from read-index eviction bookkeeping

Compare the actual slice LRU algorithm with a key-to-list-node LRU using the same locked access protocol, resident bytes, duplicate-admission behavior and singleton exception. Indexed buffer contents are unchanged. Test-only model, no filesystem or network work in the timings. Across each 8,192-operation mixed admission/lookup loop, returned items, charged bytes and sampled full eviction order match.

Median time for 65,536 lookups over seven alternating pairs:

| Resident-scale fixture | Slice LRU | Linked LRU |
|---|---:|---:|
| 64 keys | 3.07 ms | 1.96 ms |
| 512 keys | 12.16 ms | 2.34 ms |
| 4,096 keys | 89.42 ms | 3.39 ms |

This quantifies bookkeeping, not S3 throughput or total occupancy. The clean variant must validate actual cache eviction and healthy offload/read/recall paths before recommendation.
