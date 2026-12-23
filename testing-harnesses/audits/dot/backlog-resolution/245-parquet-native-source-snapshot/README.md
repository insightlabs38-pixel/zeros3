# Verified native source snapshot for repeated Parquet reads

**Held promising MA88/MA90/MA91 source-cost reference**, exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Not adopting a generic ReaderAt shortcut.

Generate controlled-width 64/256/1024-column Arrow22.0.0 Parquet tables from real public Apache/HDFS/Linux LogHub byte features, 128 rows and four row groups; one wide statistics-disabled variant. These are reproducible controlled-width producer files, not naturally wide application schemas. Verify exact Arrow round trip and preserve producer code/input/output digests. Include actual prior small LZ4 and Snappy log tables. Native exact PUT and existing manifestReaderAt, existing structured codec analysis plus actual component memory-plan stage and proof. Compare bounded private copy of the entire native read and independently verify its exact committed object SHA256 before analysis, against ordinary native source. Both use the same unmodified structured parser and all logical page/codec/footer reads, same emit and native full output proof, same inspection budget. LZ4 hard-codec policy explicitly enabled in both lanes; no change to defaults.

| Fixture | Bytes / footer bytes | Native source calls stock/snapshot | Median stage wall ms stock/snapshot | Allocated bytes stock/snapshot |
|---|---:|---:|---:|---:|
| Small LZ4 | 3495 / 1237 | 58/1 | 0.883/0.492 | 509776/373208 |
| Snappy logs | 205398 / 9142 | 608/1 | 36.47/31.02 | 22337016/22757820 |
| 64 columns | 84462 / 27917 | 1288/1 | 56.84/16.03 | 3088268/2898192 |
| 256 columns | 338115 / 110980 | 5128/1 | 20.29/17.60 | 11715356/12699444 |
| 1024 with stats | 1350591 / 443204 | 20488/1 | 108.01/64.79 | 56913752/56601736 |
| 1024 no stats | 1108922 / 318271 | 20488/1 | 86.81/81.93 | 51304904/51421368 |

Four rotating pairs per file. Source bytes requested fall 2.5–4.3× to one exact source read, logical inspection bytes unchanged (including preflight/header/decoded limits); no claim of actual device read reduction. The strongest wide case saves40% stage wall, without a material allocation increase. Small 64-column wall highly variable; some other shapes have mild latency gains or more allocation. Exact output representation ID, full native reconstruction and logical budget identical every trial, all six pass. This does not establish a generic mutable ReaderAt cache, late read suppression, or source error reinterpretation. Native follow-up scope only exact private SHA-verified manifest source with bounded memory and safe fallback/stop checks, compare current native production call and race. Separately price parsed footer reuse rather than assuming all gains are due to repeated metadata.

Reproduce with exact owner and two Go tests, Go1.27 GOMAXPROCS=2; generate controlled fixtures using produce.py and pinned pyarrow22.0.0, input/output receipts included. ZEROS3_BACKLOG_245_ROOT fixture repository root and ZEROS3_BACKLOG_245_WIDE generated fixture directory. Run TestBacklogPQ245ExactSource. No cumulative work.
