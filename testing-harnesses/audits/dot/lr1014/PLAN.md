# LR1014: separate bytes avoided from decompression paid

[Dual-Density, PVLDB 20(3)](https://www.vldb.org/pvldb/vol20/p748-laspias.pdf)
restricts its compressed tier to pages at least twice as small and adapts
to I/O pressure. Don't transfer its OLTP throughput ratios. Test a limited
translation to immutable verified CAS bytes using exact round-trip DEFLATE-1
sizes on actual pinned public checkpoint slices, real Parquet files, and a
constructed SQLite file. Keep full provenance and no large published binaries.

Model 16-shard CLOCK with the same raw charges and second-sighting door,
reusing already available compressed record payloads at the same budget.
Separate all-plaintext, selective compressed retention, and hot promotion
after one compressed hit. Retain competing hot-set, scan, and medium-reuse
cases; count misses and decompression separately. This model deliberately
omits adaptive admission, timers, byte-layout/block reads, pack framing,
backing device latency, CPU and actual native compression selection. It
gives a favorable ceiling for existing compressed bytes, not a patch or a
service claim. If worthwhile, native validation must show verified parity,
cache purge/retirement, remote-vs-local timing and CPU overhead.
