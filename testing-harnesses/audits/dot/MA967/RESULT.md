# MA967: SQLite reader range allocations are dominated by the shared response stage

Separate three changes: borrow immutable representation member IDs instead of recopying the roster (1), retain only returned rows while fully validating the touched node (2), and skip a one-entry prefetch list (4). Stack (7) combines them. Two actual SQLite integrity-checked files passed 3,200 exact timed native ranges and 10 whole replays. The first 4 KiB-page fixture's wide test used a bad test offset; it was clamped and that fixture alone rerun. Only the successful per-fixture receipts enter the table. This is not HTTP or full-stack timing.

| Fixture | Lane | Baseline bytes allocated/request | Roster | Node subset | Skip prefetch | Stack |
|---|---|---:|---:|---:|---:|---:|
| dense-512 | node-crossing | 353,512 | 0.954 | 0.983 | 1.000 | 0.936 |
| dense-512 | one-page | 341,880 | 0.952 | 0.991 | 1.000 | 0.943 |
| dense-512 | spread-4k | 367,842 | 0.955 | 0.997 | 1.000 | 0.952 |
| dense-512 | wide-64k | 750,536 | 0.978 | 1.000 | 1.000 | 0.978 |
| overflow-4096 | node-crossing | 307,608 | 0.997 | 0.980 | 1.000 | 0.977 |
| overflow-4096 | one-page | 288,040 | 0.996 | 0.990 | 1.000 | 0.986 |
| overflow-4096 | spread-4k | 303,936 | 0.997 | 0.990 | 1.000 | 0.986 |
| overflow-4096 | wide-64k | 518,120 | 0.998 | 1.000 | 1.000 | 0.998 |

Borrowing the roster is the strongest isolated memory change: around 16 KiB/request saved on the 29,908-page database for small reads. No general speed claim; smaller fixtures see little benefit and timing varies. Node narrowing and single prefetch did not earn clean defaults. A fixed 256 KiB streaming stage dominates the absolute costs, so prioritize MA971 and reprice only the largest remaining changes afterward.
