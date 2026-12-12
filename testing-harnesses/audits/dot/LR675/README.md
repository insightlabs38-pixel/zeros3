# LR675: compact only when a frame is about to displace another
Inspired by [Dual-Density (PVLDB 2026)](https://doi.org/10.14778/3860016.3860037),
which uses a compressed tier under memory pressure, not by applying its
OLTP throughput results to ZeroS3. Here a single old decoded frame may
move to an exact-size literal/residual slab if it frees enough backing
for the current frame. A stricter arm requires prior reuse. Both keep
the real native decoded-capacity budget and FIFO order.

Real frame decode and 4 KiB execution from the constructed MA2077
fixture. There was no change in hit count in forward, broad reverse,
64-frame stripes, or four sweeps over a bounded 220-frame set.
The bounded trace still had 394 hits with 69 compactions, versus 394
hits and no copying under the exact raw policy. Single-victim compaction
added about 6.6% allocations in that trace. No new cache policy.
Batching several victims remains a distinct, testable alternative
(LR676); do not generalize the negative to all adaptive compression.
