# MA1398: local descriptor reuse in ordinary offline staging

On existing parallel offline repack, reuse the existing bounded per-worker pack handle reader rather than opening and closing for every verified read. This test switch covers only the ordinary compressed copy lane, not verified-raw-specific code or online maintenance. Snapshot changes and worker completion close existing handles normally. Open counts are whole-repack calls to openPack, not just the inner read worker.

| Source fixture | Stock → reuse open calls | Allocated bytes | Median elapsed; faster |
|---|---:|---:|---:|
| Few source packs | 9,365→3,170 | 81.56→79.14 MB | 577→529 ms, 3/6 |
| 40 sealed source groups | 9,557→3,418 | 84.82→82.72 MB | 647→588 ms, 5/6 |

All 24 reopens passed deep verification with exact sampled objects and matching pack IDs across each pair. Open reductions and lower allocation repeated in all six pairs of both shapes. Wall results are more variable and not a universal throughput improvement. Standalone scope, descriptor lifetime and crash/race qualification follow.
