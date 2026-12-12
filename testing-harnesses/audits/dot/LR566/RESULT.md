# LR566 | Choose restart block size with both storage and read budgets

Native default local reader, whole-record DEFLATE vs 4/8/16/32/64 KiB restart blocks. Pinned ZeroS3 source and already-deflated ZIP, plus ZIP followed by 1 MiB of that source. Hashes in raw/input.log; reproduce release bytes with LR546/LR548. Use LR564's test-only file counters and the MA1724 authority/signing fixtures. All 972 signed ranges were exact, and every pack verified.

For source text, 18 signed 4 KiB reads:

| Block size | Actual allocated pack bytes | Pack-file bytes returned | File reads |
|---|---:|---:|---:|
| Whole | 1,515,520 | 912,040 | 36 |
| 4 KiB | 1,785,856 | 117,265 | 58 |
| 8 KiB | 1,679,360 | 139,368 | 58 |
| 16 KiB | 1,609,728 | 186,884 | 58 |
| 32 KiB | 1,572,864 | 268,202 | 58 |
| 64 KiB | 1,560,576 | 448,487 | 56 |

At a 7% source-text space budget, 16 KiB is the tested knee: about 79% fewer narrow bytes, but 61% more calls. The 512 KiB lane got little byte benefit and used more calls. The mixed payload at 32 KiB grew allocated bytes 0.6% and cut narrow bytes about 8%; the ZIP stayed all-raw and behaved identically across sizes. Do not default a block size based on compressible source alone. These are actual file allocations and read return counts, not device traffic, latency, or a recommendation to rewrite existing packs.
