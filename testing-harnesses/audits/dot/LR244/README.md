# LR244: a strong retained-base win, an expensive cold dependency
Four immutable release pairs, four independent frame widths, three strategies, 48 cells and 24,576 exact 4 KiB seek results in libzstd 1.5.7. [Method, paid options and true scope](PLAN.md). This is a plaintext recompression model of the first 3 MiB of each release's tar stream, not exact storage of the incoming gzip files. No default or wire change proposed.

**Position-relative slices of the prior archive** reduced incremental stored bytes in all 16 cells while the old archive was already retained (6.3–95.2%). With the union of required prior compressed base frames charged again at expiry, it lost in 15/16 cells. Every cold-read p95 worsened under the modeled 64 KiB base frame fetch. The fixed one-time template had much smaller warm/density gains and almost always worsened cold p95 as well.

| Pair / width | Independent stored → relative anchor stored | Extra expiry retention | 4 KiB fetch p95, independent / warm / cold |
|---|---:|---:|---:|
| curl / 4 KiB | 1,042,301 → 49,727 B | 716,556 B | 3,910 / 224 / 42,872 B |
| curl / 16 KiB | 825,004 → 172,962 B | 716,556 B | 12,034 / 3,093 / 30,318 B |
| nginx / 16 KiB | 753,865 → 244,098 B | 653,916 B | 8,892 / 3,159 / 29,109 B |
| zlib / 16 KiB | 1,456,867 → 1,215,634 B | 1,217,659 B | 30,068 / 29,756 / 80,269 B |

Curl 4 KiB is the exception after expiry compared with an **independently compressed 4 KiB** target; the paid 766,283 B still exceeds a single independent frame (595,262 B). Time/full object economics are not measured. The relevant question is not whether a shared anchor compresses a correlated release; it is whether a real hot workload can hide its reads and guarantee retention. Prioritize an unseen late slice and a base-frame-granularity sweep before generalizing.
