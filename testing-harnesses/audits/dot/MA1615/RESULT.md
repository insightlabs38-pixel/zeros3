# MA1615: guard flat top-page selection by eligible row count

Independent 12,500-entry synthetic holdout with repeated and
Unicode keys. Compare full sort on MA1612 vs a heap whenever
eligible rows exceed 4x, 8x or 12x the requested page.
160 exact signed XML pages with identical cursor results.
Instrument actual selected calls, so a noisy fallback cannot be
read as a heap regression or win.

The 8x guard selected the first full and small flat pages and
the late duplicate-key cursor in every pair. Median paired
CPU ratios .480, .238 and .551 respectively. A 12x cutoff
lost the full-page win on this holdout. No guarded arm used
the heap on the late flat page, confirming that small
residual pages are not a valid heap timing comparison.
Keep grouped listings on full sort and qualify the 8x guard
on real, durable uploads and signed page traversal.
