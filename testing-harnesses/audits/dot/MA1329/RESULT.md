# MA1329: separate and combine the two prune decode optimizations

Same no-copy-memo DF69/70 base for all four modes: buffered baseline,
selective reification only, streamed typed frames only, and both.
All 48 independent store copies wrote exact whole journals and
reopened with identical current values and surviving histories.

| Case and mode | Median apply alloc | Median wall |
|---|---:|---:|
| 34,560-ID deep, baseline | 36.91 MB | 40.96 ms |
| Deep, selective reification | 26.38 MB | 34.84 ms |
| Deep, streamed typed frames | 29.49 MB | 34.66 ms |
| Deep, both | 18.62 MB | 25.51 ms |
| 4,608-ID wide, baseline | 8.87 MB | 14.11 ms |
| Wide, selective reification | 7.40 MB | 12.02 ms |
| Wide, streamed typed frames | 7.70 MB | 13.07 ms |
| Wide, both | 5.96 MB | 10.40 ms |

The combined path allocated less in every timing pair than either
single path and used less wall time in 15 of those 16 comparisons.
Separate first-frame calibrations found the same low live heap as
typed streaming alone, around 369 KB of additional heap. This is
a checkpointed local lifecycle result, not a general throughput
claim. The integrated engine patch now needs its own crash/replay,
race and build qualification.
