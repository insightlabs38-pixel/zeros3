# MA1657 | End-to-end startup portfolio against untouched DF77/78

Base: `6f3505b4ce112793e6ea6245bd2485b0f8933416`, engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`.

A/B/C: stock; per-segment HMAC and journal-compare reuse alone; those plus exact digest filtering and bounded entry staging. 10 rotated triads per fixture and opener. In all 120 runs the native namespace checkpoint was adopted and an independently signed reopened response matched exact input bytes. Fixtures used 6,144 confirmed small objects and 280 mixed-width objects. This is actual application reopen, not a sum of microbenchmarks.

| Fixture / opener | Allocated B, stock → reuse → all | Allocations, stock → all | Median CPU ms, stock → all |
|---|---:|---:|---:|
| Dense / owner | 15,868,936 → 12,399,928 → 9,781,816 | 50,326 → 13,444 | 22.15 → 14.71 |
| Dense / shared | 15,338,808 → 12,392,048 → 9,511,468 | 44,108 → 13,356 | 19.12 → 13.29 |
| Mixed width / owner | 3,221,804 → 3,054,036 → 2,745,332 | 3,193 → 1,510 | 6.27 → 5.98 |
| Mixed width / shared | 3,439,292 → 3,309,568 → 3,269,936 | 2,827 → 1,436 | 5.74 → 5.67 |

The all-in experiment allocated about 38% fewer bytes on both dense cases, versus 5–15% on mixed-width. CPU is warm, fixture-specific evidence; no cold/I/O or generalized throughput claim. MA1658 qualifies the implementation as one clean patch separately. The test's experimental switches are not product configuration. No format changes.
