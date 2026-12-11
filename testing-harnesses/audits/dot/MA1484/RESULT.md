# MA1484: keep validated block-table bytes, inline short offsets

The stock restartable table builds three heap slices before serving a span. A test-only compact table leaves length and digest bytes in the verified table, computes every offset with the unchanged validator and holds up to eight offsets inline. Wider tables use one offset allocation. No storage change. Exact header, offsets, encoded lengths and block SHA-256s matched for 10 native record cases (two codecs, five geometries each) from both whole records and header-only reads. Stock full replay matched every source byte.

| Rows | Stock B / allocs | Compact B / allocs |
|---:|---:|---:|
| 2 | 88 / 3 | 0 / 0 |
| 4 | 176 / 3 | 0 / 0 |
| 7 | 320 / 3 | 0 / 0 |
| 34 | 1,584 / 3 | 288 / 1 |
| 63 | 2,816 / 3 | 512 / 1 |

The parser-and-one-row microbenchmark was faster in all ten median comparisons; for example blocked DEFLATE 7 rows was 146→43 ns, and native LZRC 63 rows was 860→337 ns. This is parse + accessor cost, not decode time or service latency. Timings are grouped by sub-benchmark, not interleaved; use the separate end-to-end test before selecting. The production port must verify table backing lifetime for full, local span and cached remote-index paths.

Copy both test files into DF71/72, then use the test and benchmark named in the receipts. The compact test type has no production call sites.
