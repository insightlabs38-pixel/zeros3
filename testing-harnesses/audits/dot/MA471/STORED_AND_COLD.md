# MA471: physical exactness and first-miss cost

On the selected chain through MA466, baseline and candidate constructed native stored Parquet representations and read four exact 4 KiB ranges from real scratch-store bytes at 16, 128 and 1,024 columns. The 16-column control remained uncached; the other two entered the owned-recipe cache. Native tests passed, including concurrent race, focused producers, vet and a standalone build. The valid output and ownership test does not measure the speed of the physical store path.

A fresh derived cache on each already-open native 4 KiB range adds about 19/115 kB of allocated bytes on a miss. Median results across two interleaved invocations with two samples each:

| Columns | Ordinary miss | Construct owned cache entry | Allocated bytes/op | Reported resident cache charge |
|---|---:|---:|---:|---:|
| 128 | 109 µs | 120 µs | 147,306 → 166,282 | 126,556 B |
| 1,024 | 627 µs | 725 µs | 993,753 → 1,108,986 | 863,372 B |

Timing includes materializing the new cache and shows occasional large host spikes. The overhead matters for one-read objects, whereas a second in-memory read can already amortize construction in these fixtures. This is not cold disk latency. The 1,024 case is intentionally wide synthetic Parquet, not an estimated typical production hit rate. Wide input names and actual source/binary checksums are preserved in raw/physical-forward/.

**Still open.** The follow-up patch explicitly excludes the internal test-only digest-bypass mode, matching the existing derived-cache precedent. Its standalone 4 KiB physical-store benchmark asserts on-disk representation output and the expected cache path at all three widths. It is not included in the above proof; verify on the new source before selection. MA474 tests a different cold lever (allocation pre-sizing) without relying on cache hits.
