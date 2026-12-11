# MA1689 | Actual mostly-live loose-layout GC holdout

Use the current DF77/78 engine with its existing loose-small-object writer setting at process start. Two owned stores have 5,120 chunk+manifest pairs each, with either 4,096 live / 1,024 stale or 1,024 live / 4,096 stale. Validate that all observed live chunks are actually loose. Compare stock, omit path retention only, and also omit constructing leaf paths. All 42 exact dry reports and 42 signed survivor responses match. No apply was performed by this holdout.

| Loose store | Process cumulative allocated bytes, stock / retention only / both | CPU ms, stock → both |
|---|---:|---:|
| 4,096 live, 1,024 stale | 24,280,712 / 24,161,176 / 22,596,232 | 93.60 → 85.65 |
| 1,024 live, 4,096 stale | 14,488,000 / 13,999,520 / 12,442,776 | 55.98 → 48.42 |

Both changes together save roughly 7% of allocation even when most files are live, and 14% when most are stale. Stat/report and reachability work still runs. [MA1688](../MA1688/RESULT.md) separately qualified exact directory behavior and the unchanged apply path. This does not claim a colder/device I/O or physical storage improvement.
