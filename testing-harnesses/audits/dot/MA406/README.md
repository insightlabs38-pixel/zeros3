# MA406: price the avoided work of keeping an inactive cache cohort

**Complete, native rollback without format selection.** Seed the exact loose cache for default → alternate → default using native authenticated frame bytes, keeping the alternate working set and optionally some prior kinds. Time the real optimizer graph build after restoring the chosen files; restoring the files themselves is excluded. Extra capacity prices use native pack header/record sizes rounded to 4 KiB, not measured disk usage for these loose seeds. MA402 independently materializes pack allocations. The exact graph matched in each of 30 runs.

| Rollback | Extra prior budget | Retained extra (pack model) | Median | Encodes | New native wire bytes |
|---|---:|---:|---:|---:|---:|
| sketch → default | 0 | 0 | 183.45 ms | 114 | 439,855 |
| sketch → default | 32 KiB | 32 KiB | 39.14 ms | 0 | 423,659 |
| sketch → default | 512 KiB | 452 KiB | 8.20 ms | 0 | 0 |
| Locality → default | 0 | 0 | 228.91 ms | 114 | 439,855 |
| Locality → default | 32 KiB | 32 KiB | 51.47 ms | 0 | 423,659 |
| Locality → default | 512 KiB | 452 KiB | 7.43 ms | 0 | 0 |

The 32 KiB groups keep all 38 option hits but no feature hits; 30 feature rows remain absent and dominate bytes rewritten even though CPU falls sharply. A 128 KiB budget selects the same cohorts because the feature cohort does not fit. Swapping the preference order at 32 KiB chose the same entries, so this does not establish the best producer order. Next: split the large feature cohort by measured cost/size or add a separate write budget; run on multiple policy traces with real allocator pressure. No live cache implementation changed.

Reproduce on MA382, copy the test to the native root, then run go test -run '^TestMA406ActualRollback$' -count=1 -v.
