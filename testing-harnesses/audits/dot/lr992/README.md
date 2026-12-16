# LR992: page-major WAL grouping can lose retained-version sharing

Same SQLite 3.55 real WAL producer and eight synthetic SQL workloads
as [LR986](../lr986/README.md). Capture exact 28/56/84/112-transaction
prefixes under the same WAL epoch and salts. Verify prefix chaining and
every archive reconstruction. Deduplicate already compressed extents
by exact content across all four retained copies. Charge headers and
the directory for each root; this is unique modeled encoded bytes, not
actual ext4, ZeroS3's CDC, an index-cache claim or write throughput.

| Workload | Raw fixed-block baseline, retained | Page-major, retained | Page-local, retained |
|---|---:|---:|---:|
| 4 KiB append | 348,778 | 661,825 | 275,049 |
| 4 KiB scattered | 1,969,568 | 1,282,273 | 1,026,152 |
| 16 KiB scattered | 7,128,129 | 4,784,489 | 2,841,711 |
| 16 KiB recycle | 1,086,910 | 2,041,658 | 1,096,596 |

The 4 KiB append single latest WAL looked 17% smaller with page-major
bundles, yet the four-version set expanded 90% after prefix sharing was
lost. Keeping each extent within one page identity recovers append
sharing and cuts retained bytes 21% versus the fixed-block baseline.
It improves 4/16 KiB scattered retention 48% / 60%. Hot and recycle
controls do not justify that layout as a fixed default. In particular
16 KiB recycle page-local is close to the raw baseline but global
page sorting is +88% retained. This is stricter evidence than
[LR990](../lr990/README.md)'s single-file advantage.

Parent DB snapshots, protection/caching overhead, and device allocations
are not counted. Before implementing an engine representation, repeat
with real native pack dedup and declared retention/source-read budgets.
Reproduce: `python3 lr992/screen.py >lr992/results.json`.
