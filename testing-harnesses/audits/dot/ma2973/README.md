# MA2973 · Integrated DF92/93 portfolio plus exact stats continuation

This one-stamp patch is the preferred combined audit artifact
for the pinned DF92/93 owner. It starts from the exact qualified
MA2968 engine and adds only the MA2971 fix so a vanished entry
cannot silently truncate a stats walk.

Thirteen intersection groups passed normally and under race,
including the DF92/93 combined oracle, exact sibling and nested
continuation, stats/verify during writes, and both abrupt
regroup restarts (96 signed ranges per phase). Linux amd64 and
arm64, exact patch reapplication and unchanged producer closures
passed. The separate [full port proof](../ma2968/README.md) covers
the 29-group portfolio before this narrow addition.

Artifact: `sealed-df9293-portfolio-with-stats-continuation.patch`.
Use this rather than stacking the independently source-stamped
MA2968 and MA2971 artifacts. No stats performance variant or
two-pass regroup experiment is included.
