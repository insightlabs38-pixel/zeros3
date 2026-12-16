# LR986: exact SQLite WAL archival page deltas

[SQLite's format](https://www.sqlite.org/fileformat.html) identifies pages
and commits in its WAL frame headers. [ALEX, 2026](https://www.mdpi.com/2076-3417/16/2/672)
coalesces page writes at the VFS; [XLL, NSDI 2026](https://www.usenix.org/system/files/nsdi26-shawger.pdf)
prices repeated writes across layers. Neither is the archival operation
tested here. Use SQLite 3.55-generated WAL from a scratch database,
4/16 KiB pages, four deterministic update shapes and 112 transactions
per panel. Keep original headers, salts, checksums and commit order
verbatim. Try independent raw/DEFLATE or same-page XOR against recent
or recent independent frames, limiting depth to one or two. Decode
exact WAL bytes then reopen against its matching base; query digest
and SQLite integrity check pass in every arm.

One-hop reduces framed bytes 9.6–55%, but the 64 isolated source
lookups cost 1.7–86.9% extra. In scattered 16 KiB pages even two
hops save 30.4% storage but cost 108.2% more isolated source bytes.
Append is the distinct control: one-hop saves 55.0% at 4 KiB and
32.2% at 16 KiB, adding 6.4% or 1.7% isolated source bytes. A whole
sequential DEFLATE control is often smaller; its arbitrary ranges
are not comparable without an index. Stored wire counts omit an
external random offset index. Counts are not device I/O or latency.

A second run matched every geometry, payload-size and query row.
SQLite salts vary normally, so exact generated WAL digests and
whole-stream DEFLATE header costs need not match a fresh run.
Reproduce: `python3 lr986/screen.py >lr986/results.json`.
