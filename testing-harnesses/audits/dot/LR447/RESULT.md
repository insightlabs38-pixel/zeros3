# LR447: one oversize scan evicts a useful persisted peer

Native DF69/70, verified loopback offload of pinned curl/nginx releases
and actual signed short and whole requests, with an engine/memory-cache
reset before the inserted scan and before the peer returns. 438 signed
responses exact, final deep checks passed. Physical ext4 blocks measured,
not only the cache's own accounting.

Without a scan, the returning nginx peer had 32 disk hits and zero
remote GETs at 1/2/4 MiB. One whole curl read (4,254,628 bytes fetched)
evicted nginx at every cap: the same return needed 17 remote GETs,
524,288 bytes, and 32 disk writes. The quarter scan (1,114,112 bytes)
had that effect at 1 MiB only; peer disk hits survived at 2 and 4 MiB.
The whole scan's settled footprint was 1.04/2.08/4.18 MB by cap; the
return replaced it with the ~545 KB nginx working set.

This establishes peer eviction on these traces, not a general
latency result or a recommendation to disable all scan caching.
MA1189 isolates prefetch versus demand/seed attribution and prices
what a stricter speculative rule costs on repeat scans.
