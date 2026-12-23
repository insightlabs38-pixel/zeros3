# F47-I2: compact implicit rooted stripe proof
**Disposition:** improved reference warrants native integration qualification. Not an accepted patch yet. Exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Successor to unit 222: derive the fixed/record/index part boundaries directly from the native validated index rather than allocating a separate three-part table per entry. Seek once at each column boundary, keep one sequential cursor and SHA state per column; preallocate only records genuinely crossing columns, bounded by (k−1) × native maximum record payload. Verify fixed bytes, each full raw record digest, complete column coverage and exact footer. Same native parity arithmetic and per-slice hashes.

Repeat the two native 84 MB rooted pack families and 46 MB nonrooted fallback from 222; add genuine dense native pack 86.67 MB with 40,974 unique 1–3 KiB records. Three geometries, three order-rotated pairs per geometry (72 exact lanes). Every data/parity column SHA and slice-digest vector matches original.

| family | geometry | stock/ref read MB | median ms stock/ref |
|---|---|---:|---:|
| mixed | 4+2 | 134.57/84.06 | 294.9/252.2 |
| mixed | 8+2 | 101.02/84.06 | 261.6/224.2 |
| mixed | 4+3 | 146.11/84.06 | 406.0/405.7 |
| random | 4+2 | 134.42/83.99 | 292.5/253.8 |
| random | 8+2 | 100.87/83.99 | 235.5/242.1 |
| random | 4+3 | 145.95/83.99 | 373.8/326.4 |
| dense | 4+2 | 139.79/86.67 | 327.1/277.7 |
| dense | 8+2 | 106.24/86.67 | 276.1/269.2 |
| dense | 4+3 | 151.32/86.67 | 423.5/349.2 |

Dense allocation overhead only 8–19 KB (previous explicit part table would grow by several MB); on larger sparse records extra 0.17–0.69 MB is principally actual cross-boundary record buffers. Nonrooted retains stock payload reads and timing close to stock, but prototype dispatch redundantly parses layout. A native implementation should select only exact rooted multiwindow geometry after the original layout is validated; no new path for ordinary one-window or nonrooted. Host variability retained in full logs. No full-set lifecycle or distributed qualification in this unit.

Reproduce with exact owner and test, Go1.27, GOMAXPROCS=2, ZEROS3_BACKLOG_223_ROOT points to earlier corpus. `go test zeros3.go zeros3_backlog_prot223_test.go -run '^TestBacklogProt223CompactStripe$' -v`. Build and panel passed. Next independently compare native protected files and omitted-column recovery, single-window/legacy untouched, extra memory and race. No proof weakening or format change.
