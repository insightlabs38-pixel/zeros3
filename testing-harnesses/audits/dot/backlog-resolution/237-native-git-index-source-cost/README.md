# Verified manifest-backed Git index source cost

**Held strong MA42-IDEA-02 reference**, exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. No native parsing changes.

Use existing generated valid Git index and authentic hiredis, plus actual public blobless bare zlib and Redis histories (exact commit and generated pack index SHA recorded). Each index is ingested normally into a native Store; existing manifestReaderAt serves the validated index parser and Concat staging. Compare four rotated pairs against one bounded owned snapshot of the exact native object bytes, followed by the unchanged native parser and staged component construction. Every later logical read goes through the same inspection-budget wrapper. Native exact representation root identity and full reconstruct proof pass every run. No malicious/malformed inputs, no format or bounds changes.

| Bytes / objects | Native ReaderAt calls stock/snapshot | Native logical source bytes stock/snapshot | Stage wall median ms stock/snapshot | Total allocated bytes stock/snapshot |
|---|---:|---:|---:|---:|
| 4208 / 112 | 11/1 | 12156/4208 | 0.079/0.028 | 220996/86480 |
| 80564 / 2839 | 12/1 | 230316/80564 | 0.877/0.221 | 514272/320976 |
| 132364 / 4689 | 14/1 | 378316/132364 | 0.872/0.531 | 623488/487656 |
| 1976668 / 70557 | 68/1 | 5647756/1976668 | 10.814/7.470 | 4574100/4697792 |

Read-call count and native logical bytes fall substantially, but OS/device bytes are not measured. The largest authentic index improves wall31% and increases allocation about3%; tiny ones avoid repeated verified read allocation. Exact logical inspection charges remain identical. Parser, fanout/sort/offset/checksum verification and component storage unaffected. Snapshot path in this experiment is only a reference and does not establish mutable ReaderAt safety. For native adoption restrict to the existing immutable verified manifest source, exact whole manifest SHA and bounded memory; preserve cancellation and ordinary fallback, check sufficient inspection budget, and measure the actual production call path including digest proof.

Reproduce with exact owner and included tests, Go1.27 GOMAXPROCS=2, ZEROS3_BACKLOG_237_ROOT and ZEROS3_BACKLOG_237_EXTRA set to local fixture roots. Acquisition receipts contain public commits; pack indices produced by git's blobless clone negotiation may vary, so verify actual acquired SHA rather than claiming a fixed remote pack.
