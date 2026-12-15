# MA3708: price tiny predictor reset without a second window pool

The MA3692 dedicated pool activated, but reallocated full
window objects and did not transfer a consistent speed gain.
Retry only with the existing pool. Mark its head clean after
clearing the exact touched slots on release of a tiny unit.
If the next unit uses that same clean head, it does not need
a full clear. Otherwise leave old initialization and
selection unchanged. Record actual elided clears separately
from eligible units. Main controls are the two authentic
wheel layouts; stop this line if the single-pool retry is
still mixed. No new default or wire change.

Both duplicate stock arms force the old full clear even
when they inherit a clean pooled object from a preceding
candidate arm. This avoids crediting the baseline with the
candidate shortcut during interleaved measurement.
