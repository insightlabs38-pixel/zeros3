# MA3024 · Three-point rejection remains exact but timing is mixed

The exact one-digest case was 0.181× CPU versus fused (8/8),
with allocation 27.97 MB→4.4 KB across 32 comparisons per
capture. The foil with all three sample positions equal and one
different intervening row matched the independent result.
All 264 math captures, 18 signed archive pairs, and independent
DF93 oracles passed.

Most phase controls stayed near A/A. Late disagreement was
1.080× CPU against A/A 0.932× and disjoint was 1.070× against
1.024×, even though neither uses the single-digest table skip.
Do not infer a universal regression or default win. Keep the
specialization pending a test that avoids the per-row branch
on the general path entirely.
