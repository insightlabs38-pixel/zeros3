# MA3019 · Whole-list reservation improves repetition but stays experimental

Compared with fused diff, repeated rows allocated 27.97→
0.33 MB per 32 comparisons (−98.8%), and the 65,536-row
short-distinct-tail case allocated 111.85→6.93 MB (−93.8%).
CPU fell 63% and 60%, respectively, all eight pairs. The
earlier low-cardinality-prefix/high tail regression did not
reproduce in that same lane under whole-list sampling.
However the later-shift control and late-disagreement
control were slower beyond their observed A/A medians.
Because the latter does not run the sample at all, the
timing difference is not a causal claim. Keep this variant
out of a default until the broader controls clear.

All 216 arithmetic captures, 18 signed archive pair
comparisons and independent DF93 oracles matched. Exact
distinct counts never depend on the witness.
