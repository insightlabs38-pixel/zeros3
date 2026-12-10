# DF63 audit portfolio: exact patches and where they help
All patches below are audit artifacts against the closed DF63 source at ed7845dbe22cbea82ff60203d6208f77333a4e24. No production branch was changed; local race/producer checks and Linux builds are in each report.

| Standalone patch | Useful scope | Boundaries |
|---|---|---|
| [MA854 short-only output sizing](MA854/RESULT.md) | Native short representation stream path; signed SQLite/CARv2 4 KiB allocation improved about 80% under [MA852](MA852/RESULT.md). | Small partial ranges only. Whole hints and Git fallback not selected. |
| [MA859 native Parquet range parse-once](MA859/RESULT.md) | Request-local recipe parse reuse. Two wide verified fixtures in [MA858](MA858/RESULT.md) took about 43% less CPU. | No whole/closure changes, new cache, format or relaxed resource guard. |
| [MA863 Range + Parquet leaf expansion](MA863/RESULT.md) | Qualified superset of MA859: shared-leaf cleanup passed, and wide leaf enumeration used 41–43% less CPU in the independent measurement. | Whole Parquet decode held. The [MA865 optional composition](MA865/RESULT.md) combines MA854 + MA863 with signed route proof, not additive timing. |
| [MA866 native SST range parse-once](MA866/RESULT.md) | Wide raw/Snappy native ranges used 35–47% less CPU on MA864; independently qualified against hard LZ4/Zstd and exact native range counters. | Small tables showed less benefit. No prefix optimization, whole decode change or new persistent cache. |
| [MA843 Git inflater and ownership stack](MA843/RESULT.md) | Bounded Git inflate/leaf scratch, actual REF-dependent promotion, single compressed part read borrowing. | [SHA-256 results](MA842/RESULT.md) scoped to REF gains; warm whole reads and narrow controls separate. |
| [MA828 Zstd cut-point storage](MA828/RESULT.md), [Zstd read portfolio](DF63-ZSTD-READ-REVIEW.md) | Restart metadata and optional early-range improvements separately. | Do not assume incremental benefit or stack performance adds. |

### Findings to reuse without deploying a new path
- [Git range/cache evidence](MA849/RESULT.md): mixed/cold strongly favorable where full replays are frequent; one warmed object is better left on the incumbent whole-cache path. [Hybrid heuristics held](LR384/RESULT.md).
- [Git storage and retention](DF63-GIT-STORAGE-REVIEW.md): native paired storage savings were real; after natural single-format retention a 14.3% penalty appeared, correctly rejected on fresh admission by [MA856](MA856/RESULT.md). Do not change any live policy based on this bench.
- [MA857 alternate Parquet buffer sizing](MA857/RESULT.md) and several [Git alternatives](DF63-GIT-PACK-REVIEW.md) were held, with source and controls retained.

For composition, remove any prior whole-engine stamp hunks, merge only the intended substantive diffs, regenerate the stamp once, and verify unchanged per-kind fingerprints plus exact combined runtime checks. There is no combined timing claim.
