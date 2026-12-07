# LR203: Consolidate physical metadata I/O, not logical pages

[Dolt's native block store](https://www.dolthub.com/docs/architecture/storage-engine/block-store/) separates immutable chunks from physical indexed files; [Kopia](https://kopia.io/docs/advanced/architecture/) uses distinct data and metadata pack collections. [ACOS, FAST 2026](https://www.usenix.org/system/files/fast26-baron-updated.pdf) seals many independently checked objects into immutable containers (§3.2). [TapeOBS, FAST 2026](https://www.usenix.org/system/files/fast26-wang.pdf) adapts placement and metadata durability to its archive substrate. These motivate unchanged compact ZeroS3 page identities in a separate local pack namespace, not replicating any of the papers' scale, device or durability results.

For two descriptor shapes and two leaf policies, generate five native snapshots apiece and mirror each generation's new pages into one real uncompressed ZeroS3 pack. Keep loose files untouched. Read the same tree from loose bytes or via the native persisted pack index, record verifier and one/cached handles. All 180 walks checked full identical rows and page digests, and st_blocks measures actual page/pack file allocations. The first fixture used a staged temp basename and was correctly refused by the native loader; the final test seals to its exact pack ID in a separate experimental directory.

| Shape / leaf target | Loose to packed retained MB | Last-root opens loose / 1 pack handle / all 5 handles | Last-root warm ms loose / all 5 handles |
|---|---:|---:|---:|
| Compact / 4 KiB | 1.360→0.872 | 109 / 81 / 5 | 4.49 / 3.40 |
| Compact / 3 KiB | 1.139→0.827 | 135 / 82 / 5 | 4.22 / 3.67 |
| Wide / 4 KiB | 2.126→1.450 | 172 / 81 / 5 | 8.42 / 5.39 |
| Wide / 3 KiB | 1.843→1.368 | 208 / 89 / 5 | 5.71 / 4.84 |

The index, record headers and footer are already charged to physical pack files; directory/inodes and process index heap are not charged. Later after four roots expire, **no whole pack can be released** in any cell because at least one live page remains per generation. Between 0.247 and 0.433 MB of now-dead packed record+index bytes stay pinned, about 25–34% of the all-root pack-file allocation. A page pack does not solve lifecycle economics on its own. No rewrite, deletion, cold or WAN claim.

Next constrain segments and pack handle count, charge selective repack and exact root reachability, and test missing packs and publication/crash ordering before entertaining a default. Run the MA380 ablation on MA372, copy both scoped test files, then go test -v -run '^TestLR203PagePacks$' zeros3.go lr202_page_geometry_test.go lr203_sealed_metadata_packs_test.go.
