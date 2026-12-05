# MA38: Authenticate binary manifests without rebuilding the chunk list twice

**Verdict:** the existing MA8 direct binary patch transfers to authenticated native storage reads on DF38. This is a new integration result, not a new algorithm or a new format. Existing JSON writes and served-cache hit behavior are unchanged.

| Independent lane | Measurement on DF38 | Decision |
|---|---|---|
| Rebased MA8 direct binary projection | Authenticated cache miss on pinned Zstd archive: 17.89→7.80 µs median (paired −57%, all five pairs −50% or better), 11,768→4,904 B and 106→18 allocations. Small archive member: 5.93→4.31 µs (paired −34%), 1,848→1,488 B and 22→18 allocations. | Qualified native improvement for existing binary format; no default change. |
| Direct parser scale | Raw binary projection at 1,024 refs: 164→36 µs, 2,061→11 allocations; at 16,384 refs 32,781→11. JSON and warm cache allocation counts unchanged; wall controls vary. | Preserve with the exact same integrity checks and SHA. |
| Canonical JSON reservation | Empty parse 952→912 B and 7→5 allocations; single row 992→952 B. Native tiny load saves ~79 B but native wall runs were noisy and median was worse. | Preserve as a small alternative; not recommended. |
| Prepared bytes on oversized segment manifest | At 80 KiB metadata, JSON 234,500→125,690 B/op (66→62 allocs), binary 228,193→116,643 B/op (68→63 allocs). Segmented and loose layout/reopened bodies verify. | Preserve a narrow heap-saving option, not a latency win. See same-binary control. |
| Binary writer stack timestamp | Identical deterministic serialized hashes; no allocation change for size or metadata controls (e.g. 472 B/3 allocations at one row, 34,904 B/12 at one rich row). Wall variation crosses zero. | Reject as an optimization on Go 1.27.0; keep exact negative patch. |

A fixed 100,000-load profile separately measured 12.45→8.54 µs/op, with sampled CPU 1.49→1.00 s (one run per variant). Stock profiles show 230 ms of hex encode/decode; SHA is still prominent in both.

The direct parser saves about **152 B per row** on the 16,384-row case. The allocation difference is 2n+2 for the positive-width pure parser controls: an intermediate ref array, the per-row hex representations and the old conversion work. The persisted exact-byte checksum and binary chunk-list SHA remain separately checked.

Native comparisons load and verify from pack or file with the host page cache warm, bypassing the served cache in the cold lane only. Signed request correctness (including scope and metadata in LR27) is separate; do not treat these measurements as client throughput. Benchmark repeat minima/maxima, raw serialized identity, and bounded scratch fixture receipts are published.

[Source audit](AUDIT.md) · [Frozen experiments](FREEZE.md) · [Reproduce](REPRODUCE.md)

Qualification: stock and direct each ran 1,368 signed retention GETs plus signed tiny/archive reads and mixed-format golden replay. The direct + prepared-byte composition passed the same 1,368 retention GETs under the race detector, independent overflow-path layout/identity checks, and a standalone build. The composition proves compatibility, not promotion of both patches. Preflight originally omitted three upstream golden files; all were restored and checks rerun. The first JSON allocation screen also exposed nil versus nonnil empty buffers; preserving nonnil empty buffers fixed it before scored measurements.

The oversized allocation result replicated with the **same** executable toggling only re-encoding after the flush: JSON 227,579→124,288 and binary 229,152→122,703 B/op. Below the threshold both arms execute identical code, yet paired elapsed medians moved +52% and −33%, with broad sign-changing ranges. The oversized elapsed samples were similarly unstable (including a regression median for binary). Do not infer a latency effect from this host; the independently repeated allocation difference is the usable result. Holding the first encoded bytes across the flush may also lengthen their lifetime during concurrent writes.
