# LR252: native restart blocks already buy most of the cold-read win

**Completed, no new format.** Four complete tars from LR251, exact same 1,024 offsets per tar, three physical native repacks: 12,288 byte-checked local 4 KiB reads with verified chunk caching disabled. Recompressed existing ingest packs and required a rewrite, then measured native pack-file sizes and requested record bytes including headers/table. The first attempted compaction kept the pre-existing raw ingest packs; its raw control is retained but is not a restartable layout result.

| Tar | Monolithic native pack / p95 fetch | Native 4 KiB blocks | Native 16 KiB blocks | Standalone dict model, same offsets |
|---|---:|---:|---:|---:|
| curl | 4.89 MB / 58.10 kB | 6.65 MB / 4.84 kB | 5.46 MB / 10.12 kB | 7.71 MB / 4.06 kB |
| nginx | 1.40 MB / 49.89 kB | 1.84 MB / 4.56 kB | 1.55 MB / 8.54 kB | 2.19 MB / 3.40 kB |
| Lua | 0.404 MB / 37.15 kB | 0.480 MB / 4.50 kB | 0.433 MB / 11.41 kB | 0.499 MB / 4.19 kB |
| zlib | 1.66 MB / 228.02 kB | 1.80 MB / 39.92 kB | 1.70 MB / 36.79 kB | 1.80 MB / 8.23 kB |

For curl, 16 KiB native blocks trade 11.6% more pack space for 5.7× less p95 data per read. Native 4 KiB blocks are smaller on disk than the standalone dictionary model for every tested tar and near its read budget on the three predominantly text cases. The zlib archive still has a substantial cold tail. Inspect which records fall back to whole verification rather than proposing application-wide dictionary integration. Table uses decimal units; raw/native.log has exact integers.

Pack-file sizes include native record/table/index bytes but not all store metadata. The observed read bytes are application-requested local pack payload and framing, not kernel device traffic, remote RTT or end-to-end latency. The dictionary column is an independently checked model, not a persisted native stack. Reproduce with PLAN.md and use the corrected repack harness.
