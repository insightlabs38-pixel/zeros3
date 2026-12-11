# MA1479: full-only two-touch admission without hit recency

Native cap-64 pressure run on 160 distinct lookup paths backed by two validated native pack images. All 57,600 returned dictionaries matched expected verified bytes. File-layer read-byte counts include the complete index validation; storage-device latency was not tested. Three rotated rounds, 768 requests per arm per round.

| Tape | FIFO misses / file bytes | Two-touch LRU | Two-touch FIFO | 
|---|---:|---:|---:|
| Fits | 32 / 1.34 MB | 32 / 1.34 MB | 32 / 1.34 MB |
| 65-context loop | 768 / 32.09 MB | 85 / 3.55 MB | 85 / 3.55 MB |
| Scan | 696 / 67.36 MB | 527 / 51.56 MB | 498 / 48.93 MB |
| Shift | 309 / 30.75 MB | 270 / 28.41 MB | 282 / 29.62 MB |
| Reuse beyond ghost capacity | 768 / 75.57 MB | 576 / 58.09 MB | 576 / 58.09 MB |

Removing per-hit recency preserves the benefit on fitted and over-capacity controls, improves the scan tape, but sacrifices adaptation. In the first 64 requests after the shift, misses were 26 (incumbent), 38 (two-touch LRU), and 43 (two-touch FIFO). Do not infer a runtime performance win from these elapsed numbers: this experiment changes misses while timing warm-file reads. Explore adaptation and the cost of updating the current bounded FIFO under actual concurrent hits separately. No default. Reproduce with the test-only engine diff and the supplied Go test at DF71/72.
