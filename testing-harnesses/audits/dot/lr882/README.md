# LR882: Expiry batching versus writer latency

[Primary papers](SOURCES.md) motivate measuring visibility beats,
not just maintenance throughput. This model prices a simple FIFO
writer queue with 128 aborts, 64 regularly scheduled foreground
writes and one synthetic barrier per group. A finished group
rejoins the tail, close to the prototype's explicit per-group
resubmission. Real object batching, reader latency, filesystem
contention, and recovery are *not* represented.

Reproduce `python3 lr882/queue.py`. At the denser, smooth synthetic
profile (median of three offsets, no cancellation):

| Group | Barriers | Expiry finishes | Foreground p95 |
| --- | ---: | ---: | ---: |
| 1 | 128 | 31.49 ms | 0.48 ms |
| 4 | 32 | 15.45 ms | 0.52 ms |
| 16 | 8 | 6.11 ms | 0.85 ms |
| 64 | 2 | 2.75 ms | 1.37 ms |

At synthetic cancellation 0.85 ms, in-flight 4/16/64 groups can
acknowledge 4/16/64 additional members, versus zero in these
particular serial offsets. The burst profile is phase dependent and
can reverse the ordering; it is not a case for selecting the largest
group. Keep size 16 in the initial durability experiment, then test
4/16 against 1 with actual foreground writers before selecting any
default. The per-pass cap and expiry scheduling are unchanged.
