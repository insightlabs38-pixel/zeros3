# Native compact entropy predecessor index: full reference integration

**Held complete native reference, not accepted default**, exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Independent candidate engine caf6d6cd1284ffb2021a5bf5e1a2072fb88d6144, exact replay. Successor235.

Native parsed seeker builds a compact immutable 4-lane predecessor bitmap only for frames with at least 1024 blocks and no fallback blocks. No index for short frames or any frame containing a fallback; existing full state scanner and fallback order retained. Interleaved word layout, exact native last tree/FSE definitions, unchanged existing parsers and errors. Index backing plus conservative per-frame directory cost charged to the existing derived cache. A read retains its immutable seeker independently of eviction.

Actual native canonical representation builder and full output SHA proof on real zstd archives, exact native range reconstruction within and across compressed blocks, exhaustive origins and complete native state equality; derived cache charge and exact identity, independent concurrent native read sources after cache eviction. Final normal all four actual frames pass, including 229-block control (no index), 2018/6198-block test and 1850-block corrected focused race fixture. Source map and compiled DF45 producer identity passed initial final-source normal build; corrected actual concurrent range race passed on focused 1850-block frame.

| Blocks | Index backing | 128 late state queries ms stock/index | 12 actual late ranges ms stock/index |
|---:|---:|---:|---:|
| 229 | 0 B | 3.55 / 3.58 | 316.35 / 361.34 (same scan, noisy control) |
| 2018 | 1024 B | 4.85 / 4.39 | 251.12 / 265.36 |
| 6198 | 3104 B | 6.53 / 4.34 | 252.82 / 239.48 |
| 1850 | 928 B | 4.65 / 4.25 | 243.57 / 254.42 |

Four rotated runs of each, actual range medians noisy: 229-block A/A control differs by 14% even though neither lane indexes, so no defensible end-to-end native win established. Isolated long-frame state processing is consistently less work and 34% faster in final longest lane, but remaining replay dominates. This preserves a fully implemented native direction instead of defaulting a narrowly positive microbenchmark. Consider targeted very-long/high-frequency restart workloads and index construction admission before any default. No accepted patch count change.

Initial concurrent test shared a request-local source's mutable codec trace between unrelated requests; race detector correctly reported that fixture problem. The corrected test owns each reader source and trace as the actual request contract requires, while sharing only immutable seeker/components, the Body ReaderAt and the supported cache. Initial failing receipt and final corrected focused race receipt both retained; no claim that the production source or immutable index itself had a race. Shorter real race archive uses first8MiB of the same concatenated source list, zstd1.5.7 -3 target1024; exact SHA recorded.

Reproduce with held-native.patch and included tests against the exact owner, Go1.27 GOMAXPROCS=2, same source archive construction as235; use ZEROS3_BACKLOG_235_ROOT. Run TestBacklogEntropy238Native, TestBacklogEntropy238FallbackIndex, TestDF45ProducerIdentity. Focused race: TestBacklogEntropy238Native/source-race-1024.zst. No cumulative or native default change.
