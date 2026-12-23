# 196: per-reader verified top-node retention

**Held, not adopted.** Exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, base engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, experiment/replay c74389d3bcdecabd91f866a4f7fa270963cb490a. A reader pinned to one immutable volume generation retains its verified top map node only if its backing capacity is <=4096 bytes. The atomic pointer is generation-scoped, writer views are unchanged. No new on-disk format or proof change.

Initial 64 native interleaved workloads exact at 1/2/4/8 readers, hole and mixed. Median milliseconds for stock → candidate:
- hole: 25.64→23.66, 24.05→16.35, 33.68→14.04, 36.31→11.90
- mixed: 31.85→22.13, 16.63→14.06, 17.82→14.16, 14.96→14.04

Several stock measurements included large host scheduling outliers, so confirm with three additional interleaved pairs of the one-reader and eight-reader lanes:

| Lane | Stock median ms | Candidate median ms |
|---|---:|---:|
| hole, 1 | 17.404 | 21.098 |
| hole, 8 | 14.355 | 12.823 |
| mixed, 1 | 23.839 | 24.825 |
| mixed, 8 | 16.308 | 15.459 |

The repeat suggests modest multi-reader improvement at the cost of single-reader regression and extra pinned memory per handle. Not sufficient for a general default. Retain experimental patch for future high-concurrency workloads instead of adopting it based on the noisy initial panel. Exact mixed reads and reopened deep verification passed; focused race includes pinned old/new generation verification and eight concurrent mixed readers. Producer identity and replay passed. Standalone focused binaries do not establish strict retire-all or full-suite coverage.

Reproduce with the experimental patch on the exact owner source, included ordinary and generation tests; run TestBacklogVolume189Readers (real corpus as in 189) and race TestBacklogVolume196Generation plus mixed/8/0. Raw initial and confirmation receipts retained.
