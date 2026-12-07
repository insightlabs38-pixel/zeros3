# MA484: exact read-only stream tables without temporary ordinals

Both sources passed two process orders, with equal decoded segment cuts, full page structs, value/level stream digests and item counters in each of three widths. The candidate proves the ordinal tables are absent in the wide split read path and present in the unchanged narrow/general forms. Actual stored-read and parallel codec controls passed.

Native uncached in-memory 4 KiB benchmark:

| Columns | Baseline → direct allocations/op | Baseline → direct bytes allocated/op |
|---|---:|---:|
| 16 | 243 → 243 | 37,920 → 37,920 |
| 128 | 608 → 480 | 109,936 → 107,888 |
| 1,024 | 3,270 → 2,246 | 678,576 → 662,192 |

The count matches the expected one less allocation per present one-node stream, and byte savings are 2.4% at width 1,024. Timings included severe order noise at 128 and were slightly worse at 1,024; no adoption based on allocation count alone. An exact fixed-work physical CPU check analogous to MA483 is queued.
