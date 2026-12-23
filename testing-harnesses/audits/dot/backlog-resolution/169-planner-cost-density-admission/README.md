# 169: Native same-rank P cache admission with observed trial-time density

F20-I009, follow-up to 166 actual native scoped 1MiB budget pressure. Exact pinned DF139 owner 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Test-only experimental source records P-entry trial generation times: serial pair option generation wall duration, and sum of actual native parallel trial timers. This is a producer-work proxy, not exclusive CPU accounting. Remember it by full native cache directory/key in the test process across Store closes; this models available cost metadata, not a new persistent cost format or cross-executable identity.

Keep original rank/recency eviction of lower-rank unused files, then consider previous unused P files of lower observed trial-time/allocated-byte density for incoming P data when additional space is necessary. Never evict files used by current pass, current writes, unmeasured peers or same/higher density; shared segments are not treated as independently reclaimable entries. Existing budget/space gate and cache key/frame/CRC/producer proofs unchanged. No full GreedyDual aging model, no production source change.

Exact same native nine objects, scoped accesses and reopen as unit166, with cache-off reference, stock 1MiB and experimental 1MiB. All actual 21 planned states matched their scope-specific uncached reference and all retained bodies/deep verify passed. Actual final results:

| Repeated six scopes | Stock | Density test |
|---|---:|---:|
| CPU total | 11.41s | 10.74s |
| P option hits / misses | 12 / 28 | 13 / 27 |
| Feature hits / misses | 5 / 13 | 0 / 18 |
| H price hits | 18 | 18 |
| Evicted / skipped | 26 / 15 | 28 / 13 |
| Written entries / bytes | 26 / 1,796,250 | 32 / 2,287,465 |
| Peak native allocated cache | 962560 | 1019904 |

12 actual same-rank P file evictions allowed, 20 measured cost keys. Repeat CPU nominal -5.9%, one extra P hit, worse feature reuse and +27.3% writes; one run per arm with first-three-scope CPU9.24 vs8.12s already variable. This does not justify the alternative or claim a measured win. Historic GDS cost-model upside does not directly translate after DF125 segment grouping and current native price/plan caches. Held. A production-worthy policy must charge the real physical cost of segment retention, trial generation, recency aging and feature dependencies, with independent holdout and actual durable metadata lifecycle. No default or cumulative work.

Reproduce Go1.27, GOMAXPROCS=2 and ZEROS3_LZRC131_ROOT; apply experimental patch to exact DF139 engine, TestBacklogCache169, compiler producer identity test (owner helper used and verified; stamp intentionally only for scratch candidate). Full raw exact plan and cache receipts and independent replay.
