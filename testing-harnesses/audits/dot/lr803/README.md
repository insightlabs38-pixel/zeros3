# LR803: Real encoded record prices reverse several retention results

Keep LR802's policy and 1/4/8 MiB budgets, but price each chunk using
ZeroS3's stock independent compressor plus native record/index framing.
The exact native writer produced a 4,692,542-byte pack from 48 raw and
48 compressed sample records; every digest passed verification and sizes
matched the pricing receipts, including 68 bytes per record and 80 fixed
bytes per pack. The original curl CDC refs match LR737 byte for byte.

Compare six pinned [libarchive releases](https://www.libarchive.org/downloads/)
against the six curl releases as saved gzip, original decompressed tar,
and separately chunked regular file payloads in each source tree. This
is a placement replay with physical file-size prices, not a materialized
GC lifecycle or block-allocation/latency measurement.

**Known long-retention pins at the 4 MiB equal head and rewrite budget:**

| Input | FIFO → role-separated rewrites | FIFO → final file-size price | Pack touches |
|---|---:|---:|---:|
| curl decompressed tar | 0.435 → 0.127 MB | 15.50 → 14.04 MB | 10 → 10 |
| libarchive saved gzip | 0.241 → 0 MB | 27.64 → 26.72 MB | 9 → 9 |
| curl source tree | 1.75 → 4.09 MB | 19.06 → 17.21 MB | 12 → 15 |
| libarchive source tree | 2.81 → 0.885 MB | 16.09 → 16.81 MB | 11 → 14 |

Ordinary same-retention histories tied everywhere. Later alias pins
produced no strict four-metric improvement over FIFO at equal budgets.
Known-pin libarchive gzip won all six head-matched target/rewrite settings;
neither tree representation dominated in any. At this scale the online
classifier did not unlock a new multi-metric win. Keep default placement.
Next, materialize comparable final layouts, check allocated blocks and
surviving byte streams, and leave actual expiry/prune/repack throughput
and remote read performance for separate tests.
