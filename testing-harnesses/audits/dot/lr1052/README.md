# LR1052: large SQLite object blocks save IDs, not necessarily bytes

[Cloud Backed SQLite](https://sqlite.org/cloudsqlite/doc/trunk/www/index.wiki)
documents 4 MB default blocks and 16–32 byte IDs. Its [November
timeline](https://sqlite.org/cloudsqlite/timeline?advm=1&ms=brlist&t=&udc=1)
describes an experimental compressed-block branch; that is not a
trunk/default claim. [ALEX](https://www.mdpi.com/2076-3417/16/2/672)
coalesces writes before a live VFS commit; it does not establish an
archival read geometry. ZeroS3's checked range representation and
CBS are different systems.

Runnable fixed-block model: 512 MiB database, 96 mutation/read
epochs, 64 page events each, equal 32 MiB byte cache and explicit
invalidate-on-write. Report full-block transfer and 24-byte IDs,
not compression, device scheduling, latency, cost or implementation
parity. 4 KiB vs 4 MiB grouping cuts scattered cold requests only
6,141→4,823 but source input with the same cache rises 24.6 MB →
24.15 GB. Under sequential reads, 64 KiB cuts grouped cold requests
6,144→476 with source input 25.2→31.2 MB versus 440.4 MB at 4 MiB.
A much smaller manifest alone cannot nominate a block width.
