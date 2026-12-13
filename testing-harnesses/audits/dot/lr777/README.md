# LR777: upstream identity-first planning on unchanged reruns

Destination identity projection is already isolated.
For a user explicitly asking for if-unchanged, a second
idea is to project both sides first, then request full
source chunks only for keys that did not match. Model it
using MA2644's measured CMake item size and MA2600's
wide-description size, within the current response cap.

An 80–100% hit workload and a changed-heavy workload are
different. A second round trip can outweigh metadata
savings on a fast link. The model counts sized request
waves, not actual wall time or local copy/encode costs.

There are two correctness constraints before a prototype:
- Preserve exact reused-chunk counters. A current identity
  projection has no chunk count; it needs a distinguishable
  optional exact count (including known zero), or the old
  full-source path must be used.
- If a second fetch is needed, bind it to the same source
  version/publication or report a changed source. Do not
  quietly swap a new body into an old plan. Independent
  fallback and destination mutation preconditions remain.

This suggests an explicit warm-rerun experiment, not a
default on all native replication.

At 90% unchanged in the model, the CMake lane goes
3.53→0.44 MB for one additional request phase. At
100 Mbit/s the bandwidth-only saving is ~247 ms, or
~25 ms at 1 Gbit/s. The wide lane is already split
by the ordinary cap; the same 90% case goes 18.26→1.92 MB
with no extra modeled phase. Neither calculation credits
CPU savings or models the cost of a rejected encode.
