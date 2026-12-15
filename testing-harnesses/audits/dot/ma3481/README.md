# MA3481: count-only pack pricing, whole release planners exact
Reuse the engine's existing packPriceLen in the price-only path,
instead of constructing a new writer and materializing priced
bytes at each target. Preserve nil/raw current-storage pricing.
Both native ordinary and race require exact costs/plans, signed
original bodies, 112 low-level boundary/entropy cases, applied
cache replay/revert and corruption refusal.

Four ordinary A/B pairs, cumulative allocation medians:
- curl (120 objects), 261.94 -> 161.45 MB; timed CPU 769 -> 540 ms.
- CMake (33 objects), 44.19 -> 23.49 MB; timed CPU 98.7 -> 88.9 ms.

The candidate won allocation, wall and CPU in 4/4 for each family.
Do not use the median wall ratio as an acceleration promise: two
curl stock passes and one CMake stock pass were large outliers, and
MA3476 demonstrated same-stock timing noise. Curl non-outlier
stock 456/469 ms versus 449/453 ms in those two comparisons.
MA3492 directly compares two stock arms, count-only and pass reuse
and prices incompressible and repetitive native-shaped chunks.
No clean default selected yet.
