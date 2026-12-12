# LR568 | Small ordinary chunks trade retained dedup for raw archive reads

Test-only ingest grain in the native chunk/manifest/journal pipeline; no pack-format or read change. Replay three real pinned deflated ZIP revision files, keep 0 or 1 predecessors, repack and reopen. Count all newly published ingest pack bytes, including direct packs that leave no compaction work, and subsequent pack rewrites separately. All 432 signed 4/64/512 KiB reads and complete pack checks pass.

| Grain | 18 narrow reads, file bytes | Pack bytes allocated, keep 0 | Pack bytes allocated, keep 1 | Ingest pack writes |
|---|---:|---:|---:|---:|
| Stock CDC | 1,431,897 | 1,789,952 | 3,276,800 | 4,863,407 |
| Fixed 8 KiB | 155,952 | 1,802,240 | 3,604,480 | 5,392,821 |
| Fixed 16 KiB | 311,600 | 1,794,048 | 3,588,096 | 5,370,585 |
| Fixed 32 KiB | 590,112 | 1,789,952 | 3,579,904 | 5,359,569 |

Fixed 8 KiB saves 89% of returned bytes at the same 18 narrow file calls, but costs 10% more retained pack space. Its no-rewrite result does not erase the larger ingest: total pack writes for keep-one were 5.39 MB vs 5.05 MB CDC. Cold indexed reads in LR569 cut bytes comparably without rechunking. LR570 independently tests archive-wide offset shifts before any recommendation.
