# LR190: Bound compact index point reads with exact restart pairs

**Promising for metadata-dense packs; no format change.** Sample a pair every 8/16/32 rows: a uint64 physical delta and a uint16 position in the variable descriptor column. A lookup checks the whole page CRC, seeks to the sampled pair, and decodes only up to the requested row. Use a 64-bit physical coordinate even when the descriptor cursor fits in 16 bits. Exact comparisons cover two native resident inventories, a mixed cold-codec pack, generated offsets above 2^43, short tails, and single-bit frame damage. Race passed.

256-row frames, every point at equal complete-page CRC work unless marked bare:

| Fixture and read mode | Fixed frame | Stride 16 |
|---|---:|---:|
| 65,536-row signed pack, resident | 641 ns / 3.414 MB index | 506 ns / 2.309 MB |
| 40,000-row native holdout, resident | 612 ns / 2.084 MB index | 485 ns / 1.429 MB |
| 65,536-row fixture, file ReadAt (warm page cache) | 1.298 µs / 13,328 read B | 0.994 µs / 9,010 read B |

The 52-byte bare file point took 0.201 µs, but does not freshly verify the page and is a lower bound, not the fixed-frame comparator. Stride 16 adds only 41,472 B over plain elision in the 256-row signed fixture and reduces resident lookup time from 1.136 µs to 0.506 µs. For random access choose 64 rows in a follow-up: it costs ~20 KB more index than 256 rows on this pack, but the checked file request falls to 2,266 B and 0.519 µs (fixed checked 3,344 B / 0.548 µs). These are logical read lengths and warm local timing, not cold I/O or network requests.

Worth prototyping only for high index-to-file fraction. The page directory and checksum require a real pack-version design, full pack-body SHA, ordinary safe rewrite/recovery, and legacy-reader policy. Do not convert files in place or treat these CRCs as authentication. No compatibility or changed runtime claimed. For the raw Go models, see code/; use the three generated fixtures in LR189 (MA344 signed, MA210 holdout, MA218 cold). GOMAXPROCS=2 and GOGC=73; use TestLR190* / race, BenchmarkLR190RankPoint (55/65 ms, five repetitions), and BenchmarkLR190FilePoint (80 ms, five repetitions). [Primary sources](SOURCES.md).
