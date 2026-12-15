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
| Signed tensor window reuse | [MA4002](ma4002/RESULTS.md), 12 → 9 decodes at 1 MiB, 23 → 16 wide | [Clean 256 KiB carry](ma4032/README.md) qualifies scoped requests and no tiny carry; [clean copy removal](ma4030/README.md) is independently qualified for an output-sized allocation saving |
| Tensor directory offsets | [MA3996](ma3996/RESULTS.md), much lower index work on tiny windows, no robust timing | Hold offset table; do not change defaults |
| Isolated entropy pricing | [MA3990](ma3990/RESULTS.md), random and near-threshold improved, BF16/text flat | [Whole planner](ma4004/RESULTS.md) unchanged, no reliable speed; profile its large allocations in MA4018 |
| Exponent-only windows and shared tables | [LR960](lr960/RESULTS.md) exact generated BF16; [LR966](lr966/README.md) shared-table gains mostly erased by cold reads | [LR964](lr964/RESULTS.md) confirms 15.53% vs independent pack at 4 KiB; hold codec decision until actual kind-8 controls in MA4026 |

| Managed table memory | [MA4012](ma4012/RESULTS.md), real Roslyn and five smaller CLR/DEX fixtures | 20.5 KB saved out of 266 MB Roslyn allocated; hold and profile real replay in MA4028 |

Each patch applies to its named pristine owner. Do not stack
producer stamps. Read the paired controls, patch inverse and
receipt before porting. Other audit patches are not implicitly
superseded by this portfolio.
