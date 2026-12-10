# LR425: equal-byte bins vs. sampled references for exact range seek

**Disposition: no production change.** The lookup-only upside is under 22 ns/seek on the admitted real wide archive and is not shown to matter on signed reads. The second eligible real archive exceeds the scan bound; the authentic SST is below the actual serving guard. Keep the existing sparse stride as the simple portable option.

- [SEA 2025 static-index comparison](https://drops.dagstuhl.de/storage/00lipics/lipics-vol338-sea2025/html/LIPIcs.SEA.2025.5/LIPIcs.SEA.2025.5.html) compares sampled B-trees, learned indexes and compressed monotone indexes on much larger static datasets. It motivates comparing direct exact search, sampling and compressed alternatives separately, not importing their results.
- [ESA 2026 PARROT](https://drops.dagstuhl.de/storage/00lipics/lipics-vol388-esa2026/html/LIPIcs.ESA.2026.15/LIPIcs.ESA.2026.15.html) partitions the universe with high bits and uses ordered structures inside bins. Here bins are a small **static** array holding starting reference/offset only; length scanning stays exact. Do not call this a PARROT implementation.
- [SEA 2025 Elias–Fano rank/select](https://drops.dagstuhl.de/storage/00lipics/lipics-vol338-sea2025/html/LIPIcs.SEA.2025.23/LIPIcs.SEA.2025.23.html) is a reminder to price support metadata and density, not just encoded points. At 296 B for the existing sampled table, this batch did not add Elias–Fano plus rank/select indexing.

The runner extracts the frozen production Gear scanner from the closed DF67/68 source, slices two exact repository source archives and one generated RocksDB fixture using CDC, and compares fixed, skew and >4 GiB controls. The bin prototype uses 8 bytes per bin, no more bins than stride-32 points, caps worst-case scanned refs at 64 and falls back by admission above 4 GiB. Tested exact start/predecessor at every boundary and boundary-1, final byte, and 65,536 deterministic offsets per trace. Nine randomized repetitions. Only ref-array seek timed; no cache, decoding or I/O. Authentic archives are two versions of one repository, not independent tenants.

| Source | Refs | Stride-32 bytes | Bin bytes | Maximum scan | Stride-32 vs. bins, uniform / clustered |
|---|---:|---:|---:|---:|---|
| DF67/68 archive | 1,158 | 296 | 296 | 40 | 46.9→30.6 ns / 29.0→8.0 ns |
| DF65/66 archive | 1,124 | 288 | 152 | 72 | Bin rejected |
| Wide uncompressed SST fixture | 56 | 16 | 16 | 30 | 26.4→26.2 ns / 21.7→21.8 ns; below serving guard |
| Fixed synthetic | 2,048 | 512 | 512 | 32 | 50.3→28.8 ns / 22.7→17.5 ns |
| Skew synthetic | 2,048 | 512 | 272 | 512 | Bin rejected |
| Beyond 4 GiB | 2,080 | 520 | — | — | Bin rejected |

Stride-16 doubles point bytes; it helped some clustered queries but did not consistently help uniform requests. Dense binary search beat stride-32 on several clustered sources. Capture actual traces before changing the default scan geometry; per-shape policies, new formats or extra branches are not justified by this study.
