# LR27: Tiny objects pay for metadata twice

**Verdict: native-format storage opportunity confirmed; grouped canonical manifests remain research.** Existing opt-ins only. No production patch, format change, removed digest or weakened durability barrier. Baseline DF38 `7a97e801e273c9a56317590a25b14cfd5549bb70`.

## Native store, not just serializer size

Three pinned releases (curl 8.10.0, libarchive 3.8.10, Zstd 1.5.7), and two equal-length generated cohorts with independent vs shared payload bytes. Five cohorts × six format lanes × three fresh stores each. Authenticate current/snapshot manifest bytes, verify S3-signed whole and partial bodies and metadata after reopen, assert expired path 404; `Verify(true)` passes per store. Stock namespace history really grows on identical-body metadata updates and is pruned back to zero history, with one snapshot-only object still readable.

Allocated regular-file KiB, nearest integer (three-rep median for each lane; ext4):

| Cohort | Loose JSON ingest | Packed JSON ingest | Binary manifest only | Binary manifest + binary J2 | Packed JSON retained | Both retained |
|---|---:|---:|---:|---:|---:|---:|
| curl | 884 | 244 | 216 | 200 | 292 | 244 |
| libarchive | 848 | 220 | 192 | 176 | 264 | 220 |
| Zstd | 1016 | 252 | 220 | 196 | 308 | 248 |
| Generated unique | 1496 | 404 | 356 | 332 | 484 | 404 |
| Generated shared | 876 | 224 | 176 | 152 | 304 | 224 |

- Default packing cuts allocated bytes 72–75% at ingest versus loose, despite **increasing apparent file lengths** by 9–12% in these fixtures. Even after loose GC, packed stores are smaller on filesystem blocks. Directory inode/block usage and SSD write amplification are not included.
- Binary manifests alone cut the engine's manifest accounting 44.1–44.5% and regular-file allocations 11–21% at ingest, 11–18% after expiry. J2 framing **without** binary records adds 3–7% allocations at ingest. Binary J2 cuts journal file bytes 44% relative to J2 JSON at ingest, 33% after expiry with the ordinary offline history-prune command (it opens without asking to write binary records). Both stock opt-ins save 18–32% at ingest and 16–26% retained compared with packed J1/JSON. Do not recommend default changes on small local stores alone.
- Dedup factor is not total store factor. Current synthetic unique and shared bodies each present 174,608 logical bytes. Unique reachable payload drops to 5,456 bytes in the shared cohort, but packed J1/JSON still allocates 229,376 bytes; its reported manifest and journal alone are 114,570 and 67,319 bytes. Stock packed files include manifest records; do not sum pack bytes and manifest stats.
- Stock mixed packs remain: the default 50%-live cutoff scheduled no rewrite in these lanes. Expiry does not trim the append-only journal; J1 log bytes can grow while live object count and reachable payload shrink. See adaptive repack control for the separate policy cost.

An adaptive 90%-live control rewrote one source pack per each of nine separately reproduced stores, consuming 80–315 kB of source budget. Retained allocation fell a further 18–40% and tracked dead packed bytes fell to zero after reopening, with all verification preserved. In Zstd packed JSON this was 308→184 KiB. The rewritten pack may also compress retained records; this is not a pure dead-byte sweep or a reason to increase the default threshold.

## Exact-byte encoder experiment

With a fixed 308-byte schema dictionary and full per-record framing, default-level DEFLATE leaves **31–32%** of native JSON manifest bytes even after charging the dictionary. Plain DEFLATE leaves 56–57%. The same dictionary leaves **73–74%** of already-binary manifests; much smaller gain. Every decoded record was checked against its journal-matched canonical SHA-256.

At width four, independent blocks leave 20–32% of JSON bytes and expand ~2.2 KiB per arbitrary record lookup; at width 16 they leave 10–23%, expanding 8.5–9.0 KiB. All estimates include record lengths and a per-block index and header, but not an actual pack authentication container or physical reads. Width four buys only another 6–13% over dictionary-only JSON in the three releases and unique control, versus 35% in the shared control. Do not extrapolate single-thread encode/decode samples into service throughput. A promising next test is native direct parsing of already-binary manifests and then economics of bounded verified grouping before any new format.

Matrix: **4,104 signed whole/range checks, 90 expiry checks and 90 snapshot-only reads**. Extra threshold lane: 9 complete store runs. Race/standalone receipts are in `raw/qualification.log`.

[Freeze](FREEZE.md) · [Sources](SOURCES.md) · [Reproduce](REPRODUCE.md) · [Raw and median tables](raw/matrix)
