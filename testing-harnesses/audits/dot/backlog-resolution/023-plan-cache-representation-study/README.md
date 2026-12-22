# Optimizer cache representation: compression and grouping economics

The DF125 cache uses fast deflate for disposable derived entries and groups small payloads. Unit 008 improves exact incremental group flushing. This study evaluates stronger compression and medium-sized grouping separately; no authoritative representation or planning policy is changed. Actual owned Store fixture uses evolving 192 KiB text from 6 or 24 independently seeded families, initial optimize, reclamation, warm optimize, append two versions, reclamation and quiet optimize, independent exact object reads and deep verification. Work from unit 008 source (`f997dad583d7f8526253e09f2f8d5f532bba060f`) for both variants.

## Compression level screen

The actual quiet cache is decoded and re-encoded at levels 1, 3, 6 and 9. Every payload round-trips exactly, and level 1 is required to match original payload size. Physical floor estimates one compacted small-entry segment plus independently block-rounded large entries, including current headers; actual measured cache blocks are in the lifecycle receipts. This is not a policy change or a native end-to-end A/B at higher compression levels.

| Families | Best speed payload | Level 3 | Level 6 | Level 9 |
|---|---:|---:|---:|---:|
| 24 | 1607451 | 1602128 | 1599647 | 1495450 |
| 24 physical floor | 1712128 | 1703936 | 1703936 | 1675264 |
| 24 encode time | 7.91 ms | 8.90 ms | 8.90 ms | 41.47 ms |

6-family floor 503808→499712 at 3/6 and 479232 at 9; encode time 3.21→3.48/3.75→13.83 ms. On 24 families, 74 `F` records dominate, with level 1/6 both 1454163 B and level 9 1352439 B, requiring 0.39→20.6 ms to encode those records. Stronger compression is **held**, not a native default. 3/6 save well under 1% of estimated physical cache, and level 9 saves about 2.1% at substantial CPU cost. A more targeted encoding for the feature payload is distinct from increasing global deflate level; evaluate semantic differential reuse before new code or format.

Reproduce: apply unit 008's patch to DF125, copy the three lab files and build `go test -c -tags backloglab -o cache.test zeros3.go zeros3_backlog_io_lab_test.go zeros3_backlog_cache_budget_lab_test.go zeros3_backlog_cache_compress_lab_test.go`. Run `ZEROS3_BACKLOG_BUDGET_FAMILIES=24 ZEROS3_BACKLOG_BUDGET_RECLAIM=1 ./cache.test -test.run '^TestBacklogPlanBudgetEconomics$' -test.v` (also 6 families). All trials local; no provider dependence.

## Grouping threshold (native lifecycle and budget pressure)

Change only the existing internal test variable `rgPlanSmallEntry` at run time and compare 4 / 32 / 64 KiB. Lab-only exact-byte budget override is the already published unit 017 patch; normal engine and storage formats unchanged. All six unconstrained lifecycle arms retain identical plan digests, work, applied counts, data allocation, exact reads and deep verification. 24-family 4 / 32 KiB comparison repeated twice in rotated order, medians:

| Stage | 4 KiB actual cache blocks | 32 KiB actual cache blocks | Wall ms 4 → 32 |
|---|---:|---:|---:|
| initial | 1581056 | 1503232 | 1069.9 → 1173.3 |
| warm | 1617920 | 1576960 | 764.3 → 486.9 |
| append | 1712128 | 1662976 | 167.3 → 174.3 |
| quiet | 1724416 | 1716224 | 73.7 → 75.0 |

At quiet 24 families, 80 cache files become 6; 64 KiB threshold stores more physical bytes (1773568). Small 6-family quiet cache increases from 516096 to 548864 / 589824 for 32 / 64 KiB (26 files → 6). The warm time is noisy, broad CPU or heap claims not established. Group allocation counters and heap-end observations are in raw logs, not peak RSS.

Most importantly, 24-family **adaptive budget pressure** for 20 slices: 256 KiB at 4 KiB grouping has 106 deferred at slice 19 and 16 publication transitions, versus 183 deferred and 2 transitions at 32 KiB. At 1 MiB, 4 KiB has 35 deferred, 16 publishing slices vs 169 deferred and one publishing slice at 32 KiB. None converged within 20 slices, all exact object reads and deep checks pass. Total work roughly 296–299 MB, actual final allocated cache at cap. Fewer publishing slices are not independently a win: the markedly larger outstanding deferred work is material. Wider grouping is **held**. Inode savings alone do not justify changing a cache with rank and reuse economics; a future separation of feature-group eviction from lower-ranked tiny entries or admission keyed to actual headroom should be measured under adaptive slices before default promotion. No new default or format.

Grouping reproduction: apply unit 008 then `code/grouping/lab-byte-cap.patch` to exact DF125, add the two grouping lab Go files, build `go test -c -tags backloglab -o group.test zeros3.go zeros3_backlog_io_lab_test.go zeros3_backlog_cache_budget_lab_test.go`. Use `ZEROS3_BACKLOG_GROUP_THRESHOLD=32768 ZEROS3_BACKLOG_BUDGET_FAMILIES=24 ZEROS3_BACKLOG_BUDGET_RECLAIM=1` for the four-phase lifecycle; vary 4096, 65536 and 6 families. For pressure set threshold 4096 or 32768, `ZEROS3_BACKLOG_BUDGET_BYTES=262144` or `1048576`, `ZEROS3_BACKLOG_BUDGET_SLICES=1 ZEROS3_BACKLOG_ADAPTIVE=1 ZEROS3_BACKLOG_BUDGET_PASSES=20`, with 24 families, and omit reclamation. The `raw/` receipts preserve exact per-slice plans and publication counts. Both variants have no accepted source patch.
