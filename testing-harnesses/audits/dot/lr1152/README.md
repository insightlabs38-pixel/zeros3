# LR1152: selective remote rewrite must price dwell and overlap

[DisCoGC (FAST 2026)](https://www.usenix.org/system/files/fast26-bian.pdf#page=9)
uses safe range discard where its representation supports it, and
retains a compaction path where it does not. That is not a ZeroS3
remote-object operation: an immutable bundle cannot drop its dead
subranges. [HATS (FAST 2026)](https://www.usenix.org/system/files/fast26-ren.pdf)
co-schedules compaction with reads, and [HARE (FAST 2026)](https://www.usenix.org/system/files/fast26-ye.pdf#page=4)
treats resource demands as coupled. Inference for ZeroS3: accounting
should keep time-integrated retained bytes, authenticated replacement
traffic, transient old/new overlap and foreground interference separate.
No performance figures from these systems are transferred.

The [finite model](model.js) enumerates 972 scenarios from 81 expiry
assignments, three rewrite prices and four temporary headrooms. A
second implementation enumerates all decision masks to verify each
exact oracle cost. Model objective: retained byte-time plus a weighted
copy cost. Assume a rewrite produces a verified replacement of all
survivors before the old object is retired, so both occupy capacity at
that point. Omit requests, retries, index/stub switches and grace delay.

Among these artificial scenarios, 394 benefit from an oracle rewrite;
in 334 a headroom constraint removes a rewrite selected at the largest
tested headroom. A 50%-live threshold costs more than no rewrite in 8,
and misses oracle value in 98. Example: a 43,616-byte group with one
24,576-byte survivor at time 1 and final expiry at 8. The live fraction
exceeds half, but at price 2 the objective falls 348,928 to 264,800 if
at least 24,576 extra bytes can coexist. Those counts are enumeration
results, not prevalence or economic prices.

[MA4730](../ma4730/README.md) supplies the actual no-rewrite lifecycle.
Next falsifier: forced copy of only survivors versus keep-until-expiry,
including authenticated remote read and rewrite bytes, old and new
peak, safe publication/grace, signed reads and actual collection.
Keep behind an experiment until the overlap cost and expiry prediction
are both independently credible.

The pinned engine already has the opt-in DF118 economic cleaner
(`remoteCleaning.clean`, `remoteCleanSelect`), which uses elapsed
object age as a bounded estimate of remaining lifetime and prices
two nominal live-byte reads and fixed requests, plus minimum-age
liability. This exercise does not discover a missing cleaner. It
separates the observed future-release and publish-overlap questions
from that age proxy. MA4742 is a manual exact transport holdout;
counted source ranges should be compared to the existing pricing
assumptions, not to a hypothetical no-rewrite implementation.
