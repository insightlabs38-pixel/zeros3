# LR106: Native durability cost depends on the operation and medium

Every native sample made 144 mutations. Instrumentations time the real
journal sync and watermark step separately; they never acknowledge
before the original code. The 250 µs injected sleep is a controlled
delay, not real device latency; wall time per shaped flush was often
around 1 ms under the scheduler.

| 32 callers, J2 | Actual sync calls, warm | Warm wall | Wall with per-sync delay |
|---|---:|---:|---:|
| Part updates | 144 | 5.45 ms | 157.19 ms |
| Ordinary roots | 40 | 2.46 ms | 11.81 ms |
| Mixed | 129 | 5.36 ms | 120.91 ms |

Counts and time are medians (root groups changed under load; the
delayed root median was 11 syncs as the queue collected more work).
J2 part warm native sync time summed to just 0.034 ms on this cloud
filesystem, so a no-change warm throughput claim from fewer flushes
would be misleading. The controlled delay does isolate the opportunity
when a real sync is expensive. J2 made no watermark calls in these
runs. Native v1 control had 144 watermark calls for parts; shaping that
step alone took 145.58 ms at 32 callers, vs 7.87 ms unshaped.

Compact-preview control: J2 bytes at 32 part writers fell from ~2.29 MB
to ~0.89 MB, but both still made 144 syncs. Median wall 9.44→3.95 ms
unshaped, versus 157.28→156.76 ms with per-sync delay. Codec work and
durability grouping solve different bottlenecks.

In six real part-versus-abort races, the authenticated order never
contained a later part after successful abort, and replay kept the
upload terminal. Up to eight contiguous parts per group would have
used 2–11 groups for observed 16–83 eligible records, **only an order
projection**. No early acknowledgement, journal format or batching
behavior is changed in this batch.
