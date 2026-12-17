# MA4862: selective cold decode admission vs always tracking

Mixed sharing paid while late sharing incurred CPU/latency under MA4856.
Try an internal bounded gate: after eight repeated verified page hints
among the first 128 verified pages, allow the existing second-touch
decoded cache; otherwise stop recording for the rest of the scan.
Potentially decline worthwhile later matches deliberately. No user knob,
read skipping, authentication change, cross-request cache or altered
bytes. The threshold is an experiment, not an existing default.

In the same physical mixed/late/spread workload compare stock A,
always track, early gate, stock B using rotated arms. Require exact
signed bodies, equal fresh SHA counts, no admitted late/spread entries
from the gate, actual mixed reuse, and bounded nominal retained state.
Measure process CPU, wall and total allocation, not process RSS.
