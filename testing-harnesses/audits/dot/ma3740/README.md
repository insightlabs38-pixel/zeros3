# MA3740: actual orphan ZIP seeker detaches aggregate backing

In both original wheel files, a deliberately small real cache admitted
the selected seeker and rejected the enclosing verified table. Stock
unit slices retained the table backing: 49,152 B in Pydantic and
28,672 B in SQLGlot. Copying only the needed units reduced retained
unit backing to 1,432 and 1,958 B respectively. The separately marked
metadata-pressure archives pinned 335,872 B before copying 40,330 and
1,958 B. Unchanged-cap headroom controls admitted their table and
copied nothing. Warm seeker hits did not recopy.

Native normal/race matched the original compressed ranges and
independently confirmed both admission conditions. Copying costs a small
extra allocation on first touch. The retained values describe this
specific backing ownership, not total Go live heap or timing; mixed time
does not justify a speed claim. MA3754 checks memory after collection
with only these caches retained. The default stays unchanged.
