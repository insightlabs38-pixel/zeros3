# LR466: can existing restart blocks improve DF72's read/storage tradeoff?

Integrated DF71/72 reports a substantial 4 KiB range slowdown after
default raw-pack recompression. This experiment compares only
existing codecs and keeps the compression policy unchanged. Start
from cloned raw stores using genuine source slices and a mixed
source/incompressible lane. After actual repack, compare raw,
ordinary DEFLATE, and restartable 16 and 32 KiB records. Require
actual codec counts, deep verification, exact child reads, and
exact pack-file byte accounting.

Six interleaved rounds use identical 4 KiB, 64 KiB and whole
object probes. Clear engine caches between rounds but do not
claim cold physical reads or compare across hosts. A promising
candidate must win consistent paired 4 KiB throughput over DEFLATE,
show a bounded space premium, and have no repeated whole-read
regression. Follow up with signed I/O and a separate source-family
holdout before proposing configuration recommendations.

[PolarStore (FAST 2026), §3.3](https://www.usenix.org/system/files/fast26-hu.pdf)
treats read latency as a separate codec objective from density;
its hardware-dependent log placement is not directly portable.
[Sort-Enhanced Compression (FAST 2026)](https://www.usenix.org/system/files/fast26-huang.pdf)
studies alternate clustering in a read-only file system. Here
framing size, without changing data identity or layout policy, is
the more isolated variable to test first.
