# MA3396: trim only unused tails on the covered shared-journal read

MA3389 ordinary native and shape controls showed trailing multipart
frames can cost 171,200→2,438 B in one covered read. Fully dense
or intervening-only traces saw no change with this arm. Advance
only exact tail trimming. Drop experimental gap splitting and
all counters. Keep the original read count and comparison semantics
for the same covered units. Validate a live signed tail, matching
and contradictory units, pending groups, ordinary/race and both
Linux builds; do not claim faster whole shared open.
