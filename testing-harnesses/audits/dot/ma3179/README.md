# MA3179 · Wide restore live heap transfer, balanced timing rerun

Eighteen fresh processes passed all 8,064 exact signed comparisons.
In all six paired permutations, compact sessions held about 54.55%
of either stock lane's live Go heap (about 12.59 versus 23.07 MB).
Signed reads allocated about 0.24–0.25% more. Session-open cumulative
allocation did not separate from the same-stock control.

The previous 539 ms compact observation did not recur. Median compact
wall was 0.990× stock and 1.024× same-stock; CPU was 0.966× and 1.039×
respectively. Same code had a roughly 10× wall outlier of its own,
and no arm ran a GC during its signed segment. These controls do not
attribute either individual outlier or establish a latency benefit.
They do establish the held-heap improvement on this four-session
fixture without a repeatable large signed-read slowdown.

[MA3181](../ma3181/PLAN.md) qualifies only UUID storage, preserving
descriptor validation and replies. No key arena or session policy
change is included.
