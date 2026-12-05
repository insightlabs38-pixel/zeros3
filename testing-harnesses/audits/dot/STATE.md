# ZeroS3 Dot research state

- MA55 ACTIVE, owner `e9efc51668db6ae72d410b120940e050`, lease through 2026-12-05T11:14:37Z; closed DF39.
- Independent exact screen: 1048576-tombstone read 31090784 to 4211184 B/op and 11.04 to 4.30 ms; catalog batched verification/reuse shown separately. Monotone retired-ID cursor regressed the large catalog case.
- Exact bounded query union helps hot overlap and retired runs. Absent query still allocates 197376 B/op despite no returned IDs. Next allocation profile and private packed ReaderAt scratch follow-up, then scope-selected native qualification.
