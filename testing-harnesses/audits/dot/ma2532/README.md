# MA2532: count real signed negotiation observations per flight

MA2529 finds a reverse digest index can win only after sufficient lookups
or at deep occupancy. Measure the actual tested control path before
adding retained state. Observe the existing registry under its own lock
immediately before a signed destination negotiation; no engine changes.
Start one, four and eight simultaneous isolated destination namespaces
using exact signed fixture bodies. The fourth lane adds 1 ms to the first
few stream-body reads to expose overlapping activity. Report occupancy,
exposure counts per observed flight and total stream requests separately;
a flight not observed by negotiation has zero exposures, not a missing
test. This is a controlled native workload, not deploy-wide telemetry.

Result: all 388 objects restored exactly. With no imposed delay the
one-, four- and eight-namespace lanes saw at most 1, 3 and 6 active
flights; median observations per observed flight were 1, 2 and 1.
The stressed eight-namespace lane reached seven active flights and
five median observations. The reverse index's crossover is plausible
under sustained stress, not the normal tested lanes. Keep the
stateless active snapshot and skip a retained index by default.
