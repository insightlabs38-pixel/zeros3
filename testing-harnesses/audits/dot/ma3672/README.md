# MA3672: two avoidable copies on large STORED ZIP replays

A verified native mixed ZIP contains 24.67 MB of authentic
wheel payload stored verbatim. Compare original, direct
large singleton writing, direct reading of full-window
STORED spans, and both combined (two stock arms). Whole
result retention by the caller was outside timing.

Whole read allocation: stock 92.46 MB, either candidate
67.79 MB, both together 43.11 MB. Whole elapsed medians
17.84–18.29 → 12.53 ms for both; all five pairs beat both
stock controls. The large interior range allocation was
49.35 → 24.67 MB using direct reading, with medians
10.16–10.27 → 7.17 ms. The no-large-entry control kept
the same allocation. Ordinary/race verified exact whole
and clipped compressed bytes and short-read no-output.

The existing limited-range control still used ~16.85 MB
for a 4 KiB edge, independent of this change. MA3694
isolates that read-ahead-bound problem. No persisted format
or network throughput claim; clean combination pending.
