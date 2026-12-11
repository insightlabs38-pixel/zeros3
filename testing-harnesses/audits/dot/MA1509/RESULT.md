# MA1509: qualify the smaller empty-prefetch refund

When a prefetch range is entirely resident or already pending, acquire returns no owned pages. Return its reservation immediately and skip the worker. Cold owned pages follow the original fill. The mandatory `acquire` and `readAtCtx` functions are byte-identical to DF71/72; no new admission policy, thresholds, buffer layout or source format. This is the narrow alternative to the [rejected lazy refactor](../MA1508/RESULT.md).

| Warm ranges | Stock enqueue + drain | Refund alone | Allocation |
|---:|---:|---:|---:|
| 1 | 496 ns | 60 ns | 120→8 B |
| 8 | 2.86 µs | 0.44 µs | 960→64 B |
| 32 | 11.08 µs | 1.75 µs | 3,840→256 B |

All warm timings were measured without network work in three alternating compiled pairs. Mandatory cached read widths 4/64/128 KiB kept identical allocation counts and contents. Their elapsed times were noisy, including host outliers in both directions; no mandatory-read speed claim.

The exact ready and pending controls preserved hit/wait counters and order. A partly warm object at a local signed S3 origin kept the same 26 fetched pages, five GETs, and 106,496 returned bytes. Six focused lanes passed normally and with the race detector, both Linux builds passed, and the patch applied with zero fuzz to the pinned engine. Producer keys unchanged.

Apply [prefetch-empty-refund-df7172.patch](prefetch-empty-refund-df7172.patch) at DF71/72. No remote cache charge or recency experiments are included.
