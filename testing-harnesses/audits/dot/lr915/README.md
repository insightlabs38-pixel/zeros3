# LR915: real signed pipeline splitter thread CPU

Both DF103 test engines pin the actual signed ingest
splitter goroutine and measure the Linux thread CPU clock
only around the per-batch classifier and cut loop.
Four alternating-order pairs. All **32 ordinary signed
readbacks** plus the separate SquashFS race control matched
bytes, boundaries and physical store footprint.

| Input | Stock → direct splitter CPU | Improvement in all four pairs? |
|---|---:|---|
| OpenWrt ext4 raw | 80.54 → 20.80 ms | Yes |
| OpenWrt SquashFS raw | 71.66 → 19.94 ms | Yes |
| SQLite sparse raw, constructed | 5.06 → 2.61 ms | Yes |
| OpenWrt ext4 gzip (inert gate) | 6.63 → 6.05 ms | No |

The gain is real in the eligible splitter, not equivalent
to whole-process savings; LR914 showed that distinction.
No clocks/thread pinning enter the [clean MA3375
candidate](../ma3375/PLAN.md). The initial getrusage phase
reported a zero delta on some short slices and was rejected;
the published receipts use the positive thread CPU clock.
