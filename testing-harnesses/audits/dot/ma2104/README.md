# MA2104: fix the growth tax with bounded history blocks

Test 64-slot ghost blocks and 32-slot sequential-scan blocks. Allocate
each block at its first insertion. Wrap and invalidate at the same
indexes as stock. Exactly match 90,000 native decisions across two reset
operations and repeated wrap. Charge is measured as retained Go heap
and actual Go allocation traffic for 64 concurrently held caches.

| Distinct keys | Stock live bytes | Blocks live bytes | Stock traffic | Blocks traffic |
|---:|---:|---:|---:|---:|
| 0 | 197,047 | 437 | 197,056 | 448 |
| 16 | 200,070 | 7,942 | 202,480 | 10,352 |
| 64 | 208,646 | 17,542 | 220,272 | 29,168 |
| 512 | 295,430 | 137,478 | 388,784 | 230,832 |
| 1,024 | 393,814 | 273,750 | 585,552 | 465,488 |
| 4,096 | 688,966 | 697,926 | 1,175,856 | 1,184,816 |
| 8,192 | 705,878 | 718,682 | 1,209,680 | 1,226,328 |

Progressive append in MA2102 incurred 37% extra allocation traffic
at 4K keys; fixed blocks reduce that to 0.8% while preserving nearly all
sparse savings. Full histories allocate roughly 96 more backing blocks
and retain 9–13 KB more after GC. This is a footprint tradeoff, not a
cache-policy or latency result. MA2106 qualifies the clean patch.
