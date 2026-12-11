# MA1595: dictionary memoization overlaps the existing allocation fix

DF73/74, jq/libpng cold packed holdout with default run cap.
Compare incumbent, MA1593 per-run memo, the diagnostic prefix
copy used by MA1487, and both. All 80 signed reads are exact.
Resolver counts measured in a separate untimed first request.

| Variant | Dictionary resolutions | Median allocations per timed batch |
|---|---:|---:|
| Incumbent | 63 | 3,784 |
| Per-run memo | 2 | 3,557 |
| Diagnostic prefix copy | 63 | 3,559 |
| Both | 2 | 3,555 |

The diagnostic copy captures essentially the same end-to-end
allocation reduction alone. Combining it with the memo eliminates
global lookups but not a material further allocation count.
Combined CPU was 6.7–10.8% higher than incumbent in all four
pairs. The other timing arms have large outliers and do not
establish standalone latency effects. Do not add memoization
to the selected production patch set on this evidence.
