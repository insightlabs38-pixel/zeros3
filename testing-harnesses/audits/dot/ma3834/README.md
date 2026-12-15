# MA3834: deferred CARv2 memo retention

The actual derived-index bytes retained in CAR table entries fell at both
cache caps. Each ordinary and race run checked exact header/trailer bytes,
four workloads and 36 independent CARv2 roots; repeat reads revisited a
deterministic subset of entries.

| Cache / demand | Eager memo bytes | Lazy memo bytes | Entries each |
|---|---:|---:|---:|
| 4 MiB, header only | 1,475,100 | 0 | 18 |
| 4 MiB, mixed | 1,475,100 | 327,800 | 18 |
| 96 MiB, header only | 2,950,200 | 0 | 36 |
| 96 MiB, mixed | 2,950,200 | 737,550 | 36 |

The approximate charge remained identical. This is an owned-memory
reduction, not an increase in admitted objects or a new budget assertion.
Process-level post-GC heap is diagnostic, not the memo-byte measurement.
Fixtures are generated, with eight applied checks across ordinary/race;
MA3838 independently covers real public CAR files and a clean patch.
