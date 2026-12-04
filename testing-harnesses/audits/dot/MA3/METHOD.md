# MA3 implementation map and hypotheses

Complete audited source lines 4179–6130, exact Q1 tested pin `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`; byte-identical to the same range in DF31. F18 closed during the campaign; its soft-heap-limit, optimizer candidate/locality, root codec and prior remote repair work do not overlap these locator changes.

| Source area | Audit notes |
|---|---|
| Resident lookup, duplicates, filter, merges (4179–4639) | Hash prefixes narrow exact digest comparisons; the filter may reject but cannot accept. Primaries and duplicates sort by digest then preferred physical location. Merges copy galloped spans, retain identical-length fallback cells and preserve contradictory-length accounting. OR-ing matching filter geometries saves rehashing. Reallocate only if retained capacity is excessive. |
| Pack snapshots and index updates (4640–5015) | Immutable snapshot publication, hot-first then older level, explicit retired-pack mask, dependency of batch path on single-row selection. New packs must detect contradictory lengths. Do not replace exact comparisons or simply drop old copies to save work. |
| Merge coordination (5016–5241) | Frozen levels and pointer-checked range publication protect concurrent pack-state replacement; reader snapshots retain old levels. Work and counters are split between publish-time and background merges. |
| Persisted run encoding and cache (5242–5631) | 56-byte checked rows, 16-bit resident fingerprints, bounded row cache per run ID. Writer persists data, fingerprints and directory, table metadata and CRCs before publish. Kept on-disk formats and CRC ordering. |
| Resident open, point lookup and rebuild (5632–5900) | Verified resident sections are read and decoded before point lookup. A duplicate `span` call repeats bucket and fingerprint search, including negatives. Cache hits are prior validated run-numbered rows; physical rebind and retire filtering still apply. Cold read validates checksum, fingerprint, bounds before caching. |
| Streaming scan and publication state (5901–6130) | Digest-ordered cursors, tie ordering, rebuild on observed read failure, manifest tracks immutable run files. Do not skip validation simply because pack indexes are authoritative. |

Ancillary scope only: current run binding and coverage rules, staged cursor writer, DF14/DF21 lookup variants, pack usage/downstream re-derivation and DF21 tests. These reads do not advance MA4 coverage.

A/B patches are independent. First, retain the original fingerprint span end so warm point lookups compute it once; leave byte comparisons, failed reads and fallback choices identical. Second, decode the resident fingerprint and bucket sections into final arrays via one transfer slab, retaining full CRC validation before using bucket boundaries. Check bounds explicitly before slicing. A 256 KiB buffer avoids the full-sized staging copy and old 1 MiB read buffer. Pack-table loading and record proof are untouched. Time both against the original, not as a stack.

Baseline runs are emitted by the native run writer and re-opened by the native reader. Synthetic fixed-length records and independent deterministic digests model ordinary index structures. Negative and 25%-hit warmed point lanes validate exact results first; 512 keys feed the hit set. Fixture setup is excluded. Go heap B/op is allocation volume, not a process RSS or persistent file-byte claim.

The third lane is a fixed, untuned cutoff of 12 for an equality scan in short sorted buckets, on top of the cached span. Short-bucket misses need no exact insertion point because their only internal caller consumes a range. Hits still use the exact digest and ordinary row proof. Larger buckets retain binary search; neither the table nor the fingerprint distribution is changed.

For a typical generated run the table allocates roughly four to eight fingerprints per bucket; the small-bucket guard is one predictable branch. Larger buckets continue through the incumbent binary selection. The worst-case cost of full-digest collisions is unchanged, because the equal-fingerprint row scan and its preliminary binary narrowing are not removed.
