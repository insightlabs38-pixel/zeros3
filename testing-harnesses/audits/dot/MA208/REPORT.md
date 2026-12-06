# MA208: Bound default legacy journal replay allocation

**SELECTED**: cap only in scanJournalRange, for clean full and checkpoint
replay. The scanner uses the same reader range, header, frame, checksum,
callback, retained payload and error paths. No on-disk or durability changes.

| Actual J1 store, ext4 | Replayed bytes | Baseline heap / time | Bounded heap / time |
|---|---:|---:|---:|
| 128 objects | 14,552 | 2.80 MB / 0.60 ms | 1.77 MB / 0.47 ms |
| 1,024 objects | 115,800 | 4.03 MB / 2.74 ms | 3.10 MB / 2.54 ms |
| 4,096 objects | 462,936 | 8.83 MB / 7.85 ms | 8.25 MB / 8.04 ms |
| 12,000 objects | 1,356,088 | 19.19 MB / 25.00 ms | 19.19 MB / 23.17 ms |
| 2,048 + 24 checkpoint tail | 2,712 | 5.10 MB / 3.75 ms | 4.05 MB / 3.65 ms |
| 2,048 + 768 checkpoint tail | 86,784 | 6.29 MB / 5.01 ms | 5.34 MB / 5.33 ms |

Medians, 36 opens per binary/case, rotated order, 57 exact reads per
open. Go allocation volume, not RSS. No general latency claim. Borrowing
the buffered payload independently saves only 64–232 extra bytes per
reopen and worsened multiple timings; tested preview only.

Separately, seal staging cap (preview) saved ~1.03 MB on a 14.6 KB input,
0.93 MB at 115.8 KB, and nothing at 1.36 MB. Eight matched clone rounds
per input had identical logical SHA-256, segment length and remaining
4,096 allocated raw-journal bytes. Exact reads after close/reopen passed.
Keep as a separate preview pending a larger application with repeated
incremental seal; do not infer storage savings or select from timing alone.

Native checkpoint (publication, legacy layout, tail, durability fault
model), sealed round trip and reopen, ack watermark evidence and official
DF45 producer identity passed under race in 42.285 s. Standalone build,
single-file vet and zero-fuzz apply passed.
