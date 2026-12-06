# MA128 complete: bound pack verification workspace
Selected on the audit branch as a composable patch; engine source at the branch root is unchanged. The patch borrows each verified record from the buffered stream through its final consumer, bounds body and index readers using validated section sizes, grows decode scratch as needed, and compares the body digest as stack-backed hex. The scan still hashes the exact stored body and verifies logical record digests; the specialized raw publication proof was not changed.

| Fixture | Baseline allocated B/op | Selected B/op | Selected/base time |
|---|---:|---:|---:|
| 24 tiny records | 1,839,621 | 8,537 | 0.082 |
| 192 × 768 B | 1,857,584 | 60,449 | 0.578 |
| 512 × 4 KiB | 1,908,907 | 186,528 | 0.924 |
| Large raw | 1,580,321 | 1,058,458 | 0.935 |
| Blocked | 1,845,890 | 118,097 | 0.865 |
| Native | 1,846,354 | 83,994 | 0.924 |

Time ratios are the medians of six alternated, matched rounds in the warm local verification microbenchmark. These are allocated bytes, not RSS or disk usage. The original stream and the four-mechanism variant made identical body read calls and consumed identical byte counts on all six fixtures. The final index bound sizes a separate positional section reader and is not included in those stream counters. Capping borrow at 64 KiB spent 262 KiB more per large-raw pass with no speed benefit in this panel; index-only fixed part of the allocation but did not improve timing consistently.

The baseline and prototype restored 640 byte-identical records across authentic Go source, SQLite, a toolchain image, and Yellow Taxi Parquet. The six controlled fixtures, 9,409 buffered-read parity pairs, diagnostic-class/record-order checks and targeted root/race checks passed. Root qualification covered pack ranges, compaction, physical accounting, native remote spans, and MA127/DF44 coverage. Standalone Go build and vet passed; full root suite not run. See REPRODUCE and raw receipts.
