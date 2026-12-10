# MA808: conditional effect reproduced on three ordinary archives
Used intact server-supplied tar streams (no inserted bytes or reordering), Zstd 1.5.7 level 3, fixed versions and archive/output checksums in [fixture receipt](raw/fixtures.log). Each output opens and reconstructs through the native ZeroS3 representation range path. Seven paired rounds per lane, exact response bytes and codec counters. These counts are representation blocks which are non-model and are followed by a modeled block in their own frame, not percentages of production GETs or bytes.

| ordinary input | mixed-eligible blocks | selected mixed 4 KiB: CPU, allocated bytes |
|---|---:|---:|
| Libarchive v3.8.1 | 6 / 277 | 0.192×, 0.075× |
| Git v2.51.0 | 9 / 503 | 0.123×, 0.052× |
| Exact DF63 archive | 3,312 / 5,752 | 0.243×, 0.106× |

Libarchive and Git late lanes were broadly unchanged; the ZeroS3 archive late lane unexpectedly includes the targeted condition (CPU 0.256×, bytes 0.112×). In the ZeroS3 crossing control, bytes were flat but CPU 1.213× and wall 1.160× (only one of seven CPU gains). Of the other crossing lanes, some requests do not end in a model block and therefore their measured saving is plausible, not a guaranteed crossing-path improvement. [MA811](../MA811/PLAN.md) repeats the concerning natural control in two fresh processes. Keep this separate from the ring/history work. No generalized throughput or production recommendation pending confirmation. See [native matrix](raw/matrix.log) and [ratios](raw/ratios.txt).