# MA124 complete: fewer copies on verified block reads

**MA124_EFFECTIVE.** Select patches/selected.patch on MA123, with no table-layout, pack-layout or read-window placement change. Source and test harness remain standard-library only. This is a contained allocation improvement, not a service-wide latency claim.

- **Pack-window parsing and payload.** Reuse the existing immutable bytes for metadata and compressed input. The non-cached/remote reader still makes the required input buffer. Decoded and raw blocks still copy or decode into a fresh result, and all header, dictionary and digest checks remain. A borrowed view survives eviction because no retained buffer is recycled or mutated.
- **Dictionary-free LZRC.** Decode directly into the verified output block rather than allocate a second history buffer and copy its suffix. The dictionary-bearing model and pool path remain; whole-block helper workers avoid obtaining an empty-prefix scratch buffer.
- **Discarded table scratch.** Stack-shaped storage escaped through the parser's returned slices. The 5-block, warm DEFLATE small span changed 35,472→35,944 B/op for table-only, despite 9→7 allocations; the 33-table fallback added 704 B. The compiler confirmed the move. Keep the prototype as evidence, not in the selected patch.

| CPU-pinned warm native fixture | B/op before → after | Allocations/op | Median time ratio |
|---|---:|---:|---:|
| 5 blocks, 4 KiB | 67,984 → 33,168 | 10 → 7 | 0.963× |
| 5 blocks, 64 KiB | 206,480 → 98,704 | 11 → 7 | 0.834× |
| 33 blocks, 4 KiB | 20,184 → 9,944 | 10 → 7 | 0.823× |
| 33 blocks, 64 KiB | 154,584 → 75,480 | 20 → 7 | 0.866× |

Eight alternating-order samples per cell, 180 iterations each. Warm DEFLATE used 6.5–40.1% fewer allocated bytes; fresh requests with a warm kernel cache, not cold disk, were more modest. Across eight fresh-window cells the selected-to-base allocated-byte ratios were 0.681–0.986, and time ratios 0.776–1.030. Both no-window and remote controls retain their transport path. No claim about device I/O or network timing.

**Qualification.** 216 signed HTTP ranges, 5,472 authenticated corpus spans including holdout, 13,086 exact native counter-prefix checks and byte-identical main and holdout demand logs, direct non-window ReaderAt exact position and extent, post-eviction and caller-mutation ownership, both table sizes, short final block, and 24 overlapped reads per codec. The composed prototype and selected lane were tested separately. See raw receipts for source SHA and physical counter comparisons. No other branch changed.

**Follow-up.** Measure a narrow packed-row table or validate all lengths while collecting only the requested interval and its digests, without keeping caller-owned arrays. Current results argue against changing alignment or predicting access direction, not against making its metadata path smaller.
