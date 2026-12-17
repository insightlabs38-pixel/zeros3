# MA4666: independently qualify the typed canonical registry seal

Carry the single-marshal allocation result only after MA4636 seals.
The JSON reader, validation, read-back limit and wire spelling remain
unchanged. Hash the exact canonical empty-digest bytes on either
side of the known last slot, then fill only that slot. Fall back to
the generic sealer if the typed suffix is not recognized. Rerun
typed exact output, old-reader, and signed registry transaction
controls normally and under race, plus both Linux and inverse.
