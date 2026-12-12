# LR564 | Measure the default local pack read boundary

Follow up [LR562](../LR562/) with audit-only counting of bytes returned by local pack file ReadAt. This covers the default reader where the old optional counters do not. Repeat the same B5 and pinned release fixtures, 576 exact signed range responses, and identical object bytes. This is local file traffic, not disk-device I/O; instrumentation does not measure latency.

| Fixture/range | Whole record | Blocked locality | Blocked recon |
|---|---:|---:|---:|
| B5 text, 4 KiB | 1,296,051 | 646,775 | 646,775 |
| B5 text, 64 KiB | 2,118,703 | 1,399,725 | 1,370,014 |
| Release source, 4 KiB | 1,405,647 | 516,845 | 516,845 |
| Release source, 64 KiB | 2,612,001 | 1,397,448 | 1,464,560 |

These are aggregate bytes for 24 requests per cell. Blocks reduced bytes 50–63% on 4 KiB ranges but increased call counts (108→133 and 90→114) and pack bytes (0.6% and 3.8%). Reconstruction order produces no additional 4 KiB byte gain, and the effect on wider reads is mixed. Raw aligned windows are a poor default for these sparse ranges: blocked-locality 4 KiB returned 4.07/5.82 MB when enabled instead of 0.65/0.52 MB. Keep optional windows and reconstruction layout unchanged. Next isolate sparse page geometry before drawing a conclusion about physical placement.
