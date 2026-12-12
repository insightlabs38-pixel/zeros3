# MA2102: account for the compiled-cache histories before use

On pinned DF81, a cache with no accessed keys eagerly allocates ghost
and sequential-scan rings for 4,096 and 1,024 keys. Compare the stock
constructor, first-use full allocation, and append-growth. The native
cache passed 90,000 identical decisions across ring wrap, ordinary
purge and tag invalidation. No policy or cache admission change.

Median additional Go heap bytes per cache across batches of 64:

| Unique keys | Eager | Lazy full | Progressive |
|---:|---:|---:|---:|
| 0 | 196,997 | 389 | 389 |
| 1 | 197,734 | 197,734 | 1,206 |
| 64 | 208,598 | 208,598 | 16,726 |
| 512 | 295,382 | 295,382 | 136,918 |
| 4,096 | 688,918 | 688,918 | 697,110 |

Incremental append improves sparse footprint but raises allocation
traffic 36.6% at 4,096 keys. This is cache-only, not server RSS.
MA2103 tests real Store instances. MA2104 tests fixed, lazy blocks
without copying progressively grown history.
