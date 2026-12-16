# DF110/111 independent audit portfolio

Owner: aad58753eed8bee18da5e77d9fccb7a55d18a853, read-only.
[Baseline](ma3984/README.md): all 379 root inputs authenticated;
nine normal checks, eight race, both Linux builds. All changes here
are in the audit folder on audit/dot, not in the upstream engine.

| Area | Evidence | Decision |
|---|---|---|
| Sparse projection + short hints | [MA3992](ma3992/README.md), clean one-stamp retarget; six normal, five race, both Linux | Reusable patch; older performance numbers stay pinned to earlier source |
| Typed journal suffix | [MA3994](ma3994/RESULTS.md), J2 full-scope allocated 2.61 → 1.92 MB; legacy unchanged | [Clean typed patch](ma4010/README.md) qualifies four encodings and reopen; [MA4040 signed bundle](ma4040/README.md) qualified under one stamp with warm overwrite/delete and dense growth |
| Managed spool index retention | [MA4000](ma4000/README.md), 18,432 → 4,096 backing slots at real spill; same output | Reusable clean trim; no claim about RSS |
| First spilled run and merge descriptors | [LR962](lr962/README.md) separates staging roundtrip from fan-in and metadata | [Clean first spill](ma4036/README.md) avoids the scratch payload round trip with real Roslyn equality; [clean packed runs](ma4038/README.md) retain exact sections and 56 → 2 source-descriptor evidence; clean ports independent |
| Signed tensor window reuse | [MA4002](ma4002/RESULTS.md), 12 → 9 decodes at 1 MiB, 23 → 16 wide | [Clean 256 KiB carry](ma4032/README.md) qualifies scoped requests and no tiny carry; [clean copy removal](ma4030/README.md) is independently qualified for an output-sized allocation saving; [MA4064 one-stamp bundle](ma4064/README.md) is separately qualified |
| Tensor directory offsets | [MA3996](ma3996/RESULTS.md), much lower index work on tiny windows, no robust timing | Hold offset table; do not change defaults |
| Isolated entropy pricing | [MA3990](ma3990/RESULTS.md), random and near-threshold improved, BF16/text flat | [Whole planner](ma4004/RESULTS.md) unchanged, no reliable speed; profile its large allocations in MA4018 |
| Exponent-only windows and shared tables | [LR960](lr960/RESULTS.md) exact generated BF16; [LR966](lr966/README.md) shared-table gains mostly erased by cold reads | [LR964](lr964/RESULTS.md) confirms 15.53% vs independent pack at 4 KiB; [native ext4 window comparison](ma4058/RESULTS.md) keeps the default unchanged |
| Managed table memory | [MA4012](ma4012/RESULTS.md), real Roslyn and five smaller CLR/DEX fixtures | 20.5 KB saved out of 266 MB Roslyn allocated; hold and profile real replay in MA4028 |

| CLR token lookup and row-array copies | [MA4052](ma4052/RESULTS.md), 1.06M → 0.80M allocation calls; [MA4048](ma4048/RESULTS.md), 266 → 236 MB allocated with ownership | [Token patch](ma4066/README.md) qualified independently; [ownership patch](ma4080/README.md) qualified separately; no elapsed win claimed |
| Small DEX reader window | [MA4046](ma4046/RESULTS.md), about 1.61 → 0.58 MB allocated on small DEX replay, same ReaderAt operations | [MA4060](ma4060/README.md) independently qualified clean patch; CLR unchanged |
| Delta frame construction | [MA4054](ma4054/RESULTS.md), 1.010 → 0.904 GB allocated for one tensor dry run, mixed holdout flat | [MA4092](ma4092/README.md) clean final-envelope and lane sizing qualifies independently; do not infer mixed wall latency |
| Actual checkpoint trajectories | [LR970](lr970/RESULTS.md), 27 public slices and exact coded bytes | Exponent grouping erased at 4 KiB; cold modeled anchors defeat the warm saving; [Small physical expansion](ma4104/RESULTS.md) survives archive/joint pricing; [larger eligible ZN7](ma4106/RESULTS.md) saves 23.0% / 13.1% on Pythia / OLMo, Smol stays CDC |

| Model encode/decode scratch | [Writer](ma4086/RESULTS.md) and [range](ma4088/RESULTS.md) save allocations in exact direct tests, same source geometry | Independent [signed writer](ma4114/README.md) and [signed range](ma4116/README.md) separately qualified; no additive or resident-memory claim |
| Preferred model base depth | [MA4090](ma4090/RESULTS.md) cuts retained ext4 blocks 17–22% after retirement in three true-slice families | [Larger interleaved retirement](ma4118/PLAN.md) separates shallow preference from a hard cap; no global-default claim |
| Structured recipe range preparation | [MA4110](ma4110/RESULTS.md) matched five native fixtures, two clean fallbacks and exact work; less allocation, mixed timing | [Small SST Zstd reserves](ma4140/RESULTS.md) 80.55→3.08 MB in one replay batch; [Parquet footer state](ma4142/RESULTS.md) saves per-column setup. [Actual wide writer](ma4162/PLAN.md) and [pristine port](ma4160/PLAN.md) are pending |

| Real CLR layout append | [Clean MA4108](ma4108/README.md) independently qualifies prior 14.68 MB allocation reduction with both builds/race | No sharing of offsets in real compiler; [content duplicate screen](ma4138/PLAN.md) has three new holdouts |
| Large signed model ranges | [MA4098](ma4098/RESULTS.md) 16 KiB cuts scatter, wide OLMo regresses; [MA4096](ma4096/RESULTS.md) no same-request repeats | [Physical record width](ma4122/PLAN.md) and [larger ZN7 signed demand](ma4136/PLAN.md) are separate |
| Reusable exponent tables | [LR976](lr976/README.md) F32 transfer loses 30–95% relative to independent exponent coding; [complete frame screen](lr978/README.md) retains independent split | [Native codec prototype](ma4132/PLAN.md) includes DF110's entropy retry and per-frame proof overhead; no new format |
| Compression debt | [LR980](lr980/README.md) byte-time sensitivity, not measured future savings | [Digest trace](ma4130/RESULTS.md) confirms new raw packs, not obsolete CDC; [explicit recompression](ma4134/RESULTS.md) realizes compressed quote with extra writes; [selective repack versus initial representation-only compression](ma4152/PLAN.md) pending |

| SQLite WAL archive controls | [Exact generated WAL and SQL recovery](lr986/README.md), [physical ext4 archive](lr990/README.md), and [version sharing](lr992/README.md) are separate experiments | Page-major can lose retained union; compare page-local extents before engine integration. [Salt/header control](lr994/README.md) rejects a universal split |

Each patch applies to its named pristine owner. Do not stack
producer stamps. Read the paired controls, patch inverse and
receipt before porting. Other audit patches are not implicitly
superseded by this portfolio.
