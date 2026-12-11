# LR485: write real 4 KiB-budgeted manifest/body tiles

The experimental serial writer uses exact encoded lengths and the current file offset, packing a bounded tile up to the next 4 KiB boundary without padding. Verify manifest-backed same-pack association, keep independent records, and flush bounded encoded buffers in manifest/body tile order. The one-worker setting is held for all three arms to avoid a misleading parallel baseline. Not a production replacement for parallel staging.

Ordinary, full rank and byte tiles had the same file bytes and per-digest codec/stored/logical lengths. All store verifies, 27 signed LISTs and 5,376 signed whole/range GETs matched. For 800 single-chunk point holdouts, same 4 KiB file-page starts were 520 ordinary, 0 full rank, 778 byte tiles. Median offset separation was 1,412 / 325,454 / 637 B.

| Layout | Signed LIST median | Narrow reader windows (excludes single-record fallbacks) |
|---|---:|---:|
| Ordinary | 2.18 ms | gate off |
| Full rank | 1.62 ms (7/9 faster) | 9 |
| Byte tiles | 2.02 ms (8/9) | 200 |

Warm point results were mixed: random whole p95 227→234 µs, random range 193→215 µs, sequential range 222→181 µs. One serial staging run took 616→633 ms and allocated 58.75→62.43 MB; not paired write timing evidence. This establishes real placement geometry and a modest LIST benefit, not a qualified default or cold-latency claim. Next isolate aligned direct reads of manifest/body pairs and calibrate extra writer cloning cost.
