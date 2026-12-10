# MA966: a direct STORED range is simpler than borrowing the one-use window

In every arm MA949 already caps the logical read. Direct native ReaderAt skips only the short, single large STORED case, keeps the same storage/authentication route, and cannot fire on a header crossing. Both fixtures returned all 640 timed signed bytes exactly, with four exact whole native replays. Canonical and local pack call/byte counts match in all 80 paired rows.

| Wide lane | Allocated bytes ratio | Wall ratio |
|---|---:|---:|
| 4 KiB early | 0.988 | 0.920 |
| 4 KiB middle | 0.990 | 1.000 |
| 64 KiB | 0.910 | 0.903 |
| 512 KiB | 0.841 | 0.833 |

The 512 KiB lane saves ~16% allocation, much like MA958, with a much smaller change. Prefer the direct-read version for clean qualification in MA969; do not combine both and do not assume a broad latency improvement. Single-case CPU counters are too noisy and raw/DEFLATE controls justify no timing claim.
