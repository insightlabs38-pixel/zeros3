# LR562 | Does co-access ranking reduce bytes returned on signed reads?

[RubikFS, FAST 2026](https://www.usenix.org/system/files/fast26-huang.pdf), groups access and similarity at independent compression boundaries. [MeGA](https://www.usenix.org/system/files/atc22-zou.pdf) and [LoopDelta](https://www.usenix.org/system/files/atc23-zhang-yucheng.pdf) attack restore locality by shaping dependencies and placement, not by relying on a window count alone. ZeroS3's independent records and sparse authenticated range path require a separate check.

Native B5 text and three pinned release-source versions, with 576 exact signed range responses across whole-record, blocked-locality, and blocked-reconstruction layouts. On the optional raw pack-window path, the estimator's 25–26% mean window benefit did not translate into returned bytes:

| Fixture | Window bytes: blocked locality → blocked recon, 4 KiB | Same, 64 KiB |
|---|---:|---:|
| B5 text | 4,038,656 → 4,980,736 | 6,326,733 → 7,123,053 |
| Release source | 5,772,391 → 5,792,179 | 10,544,390 → 10,171,499 |

Same pack sizes for both blocked orders. Whole-record local readbacks with windows enabled also returned fewer window bytes than blocked reconstruction on both fixtures. These are total bytes from raw window fetches for 24 requests per cell, not latency, device traffic, all pack reads, or default-mode bytes. The old pack counters do not cover the default signed path; zeros there are a missing measurement, not a free read. A direct file-boundary follow-up is needed. Do not change the default or use the estimated window benefit as a throughput claim.
