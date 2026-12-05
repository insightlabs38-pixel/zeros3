# LR55: physical Parquet header dictionaries | EFFECTIVE on highly repetitive metadata

Exact physical PageHeaders from 28 files / 43,439 headers / 1,642,317 original header bytes: native Arrow and DuckDB writers, unmodified NYC taxi holdouts, Apache ALP and streaming Brotli, and authentic Go source pages with long min/max statistics. Original files and each exact header/offset sequence have SHA-256 receipts. No new ZeroS3 format or production patch.

## Measured 64-header groups

Stored bytes include actual files' framing, CRC, offset tables, dictionaries and references. Point bytes exclude a separately charged index opened once. Across these rows the Paged8 mode uses two cold ReadAt calls, versus one for block Zstd; the original globally loaded dictionary also needs two.

| Physical fixture | Strong block Zstd stored / point B | Paged8 stored / point B |
|---|---:|---:|
| Arrow 1,024 columns, no index | 120,156 / 461 | 20,228 / 185 |
| Arrow 1,024 columns with index | 88,412 / 337 | 18,549 / 159 |
| Arrow 256 columns with index | 44,092 / 340 | 12,471 / 160 |
| Arrow 32 columns, small pages | 2,850 / 150 | 1,083 / 153 |
| NYC Yellow original holdout | 1,895 / 622 | 2,818 / 193 |
| Go source long Snappy statistics | 25,940 / 25,904 | 31,380 / 6,297 |

- Paged dictionaries keep a small offset directory resident, use compressed 8/32/128-entry pages and choose constant, packed, or Zstd reference lanes. At 64 headers, wide/repeated-group storage summed 257,431→54,341 B with Paged8. Wider dictionary pages further reduced bytes, but tend to overfetch. The 8-entry page cuts the 256-column global dictionary's point bytes from 7,353 to 160 while adding 172 B at index open. Across all 28 files, at least one paged setting reduced storage on only eight and reduced both storage and post-open cold bytes on only four.
- Hot-only inline escapes (frequent headers retained, local Zstd fallback per group) reduced storage on only four inputs at 64 headers; it did not beat direct paging on the repeat-heavy cases. A one-call exact dictionary/Zstd or front-coded/Zstd cascade beat the strong Zstd block comparator on only one of 28 at every tested geometry. Keep one-call Zstd as the broad default.
- Actual OptFSST8 code improved grouped FSST in 16/28 files, and aggregate stored bytes dropped 753,702→645,610 at 64 headers including tables. Typical encode took about 4× longer; NYC Yellow got larger. Point FSST with its own tiny payload read still needs the index and symbol table, and pays more bytes on the shortest headers. These are metadata workloads, not a judgment on the authors' string-data claims.
- Fitted Zstd (leading third for training) reduced storage in four of five usable 64-header holdouts but needed two cold reads and larger byte fetches (1.79 KB vs 0.35 KB on Arrow 256). No cross-file or new-producer generalization claimed. Whole-object Zstd serves as a storage-only floor and is not credited with indexed point retrieval.
- All sequences recovered exactly across 1,934 measured input/codec/geometry cells and 278,496 point queries on reopened file paths; random cold, random warm and clustered warm workload rows are separate. All indexes, aux tables and checksums are actually persisted. Lab readings include local pread, not media-cache flushes or network latency. Focused standard Python tests passed with both native implementations.

Handoff: selectively test Paged8 on a held-out producer or fleet with repetitious, very wide files and a small reusable index. Include metadata and component bytes in end-to-end cost, especially the extra read. Preserve current file format. Next MA94 continues the hybrid RLE / bit-packing implementation at DF41 129500.

[Primary research](SOURCES.md) · [Reproduction](REPRODUCE.md) · [Prototype](code/) · [Raw evidence](raw/)
