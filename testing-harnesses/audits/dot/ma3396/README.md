# MA3396: trim only unused tails on the covered shared-journal read

MA3389 ordinary native and shape controls showed trailing multipart
frames can cost 171,200→2,438 B in one covered read. Fully dense
or intervening-only traces saw no change with this arm. Advance
only exact tail trimming. Drop experimental gap splitting and
all counters. Keep the original read count and comparison semantics
for the same covered units. Validate a live signed tail, matching
and contradictory units, pending groups, ordinary/race and both
Linux builds; do not claim faster whole shared open.

## Verified DF104/105 patch
No instrumentation or gap splitting remains. On a second live
signed fixture the old logical request was 74,701 B and the trimmed
request was 1,520 B (race: 74,705→1,520 B); every signed object was
exact. Six normal and race groups passed, including contradictory
covered bytes, in-flight, degraded and partial groups. Both Linux
builds and zero-fuzz forward/inverse passed. The larger MA3389
measurement stays separate and is not wall-clock or storage I/O.
