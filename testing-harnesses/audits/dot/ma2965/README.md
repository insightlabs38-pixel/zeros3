# MA2965 · Sealed DF91 audit portfolio with retained-regroup improvements

Preferred single patch for the closed DF91 owner. It extends
MA2952 with the clean validation-only and bounded per-call
write-scratch changes. It does not change the on-disk format,
wire behavior or default writer. The two-pass path is not included.

Seventeen focused groups passed normally and under race,
including 464 exact signed responses per phase, two abrupt
legacy-regroup restarts, depth-three Copy/Restore under unrelated
concurrent publications, raw/blocked Repack, and the owning
pin/rep/delta decoder controls. The full patch reapplies exactly,
producer closures are unchanged, and Linux amd64/arm64 built.

[MA2964](../ma2964/README.md) independently measured 143.24→29.51 MB
cumulative allocation (all five wide pairs), 20→5 median GC cycles,
and mixed elapsed results. Those measurements are not reused as
DF92/93 performance claims.

Artifact: `sealed-df91-authority-portfolio-with-regroup.patch`.
Use it instead of stacking the earlier DF91 stamped portfolios.
[MA2968](../ma2968/PLAN.md) independently qualifies the forward port.
