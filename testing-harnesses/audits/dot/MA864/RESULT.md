# MA864: typed SST range preparation scales with actual table width
Pinned pristine DF63 ed7845dbe22cbea82ff60203d6208f77333a4e24; no DF64 physical packed-read changes. Two deterministic RocksDB format-5 fixtures (65,536 sorted rows, 1 KiB requested blocks, 8,192 actual blocks each) and one 75-block LZ4HC control. The fixture-only Rocksdict 0.3.28 wheel digest is recorded; no Go dependency. Existing Pebble v7 footer rejection stayed unchanged, outside timing.

| Fixture | Typed-only CPU / bytes allocated | Prefix-only CPU / bytes allocated | Both CPU / bytes allocated |
|---|---:|---:|---:|
| 75 blocks, LZ4HC | .955 / .872 | 1.014 / 1.071 | .952 / .818 |
| 8,192 blocks, uncompressed | .646 / .607 | .953 / .979 | .549 / .593 |
| 8,192 blocks, Snappy | .529 / .612 | .930 / .983 | .559 / .597 |

Ratios are candidate / baseline, median of nine interleaved ratios, lower better. Typed-only won CPU in all nine pairs for both wide fixtures. Compared with typed-only, the extra prefix walk helped uncompressed CPU but hurt Snappy CPU; extra allocation reduction was small in both. 1,728 native range receipts across the three admitted files matched exact source bytes and route/member counts (not HTTP request timings). Reuse typed metadata only, retaining the existing offset vector and standalone guard semantics. Do not select the prefix walk or claim broader SST results on this evidence. The runner follows MA862 and assumes the frozen Go checkout and its recorded control artifacts.
