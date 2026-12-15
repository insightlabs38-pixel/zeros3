# LR953: bounded reuse is not free residency

Apply the memory-time objective in [Linear Elastic Caching via Ski
Rental (CIDR 2025)](https://research.google/pubs/linear-elastic-caching-via-ski-rental/)
and the distinction between hits and delayed-hit latency in
[Latency-Aware Caching with Delayed Hits (NSDI 2026)](https://www.usenix.org/system/files/nsdi26-keren.pdf).
These are analogies: ZeroS3's extent cache lasts within a request
and neither the workloads nor the costs carry over.

Re-run LR952's 160 frozen traces under both unit intervals and an
intentionally bursty 64-tick pause after every seventh operation.
Charge the exact cap-summed bytes during each interval, with no
tail tick after the request ends. Skip-fit increases residency
byte-ticks in 68/160 cells under each clock; 13 of those show no
miss-byte benefit. Largest between-policy peak increase is 24 KiB.
One bursty witness saves 430,080 miss bytes at 23,310,336 extra
byte-ticks even though both peak at 256 KiB.

Byte-ticks are synthetic, not RSS, time, dollars or measured
concurrency. MA3940 measures the real signed cap-pressure direction.
Only if that survives should shared-budget concurrency and real
holding duration be priced; do not default-admit on miss bytes alone.
