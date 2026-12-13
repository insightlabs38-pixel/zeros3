# MA2648: gate source roster reuse without serializing input twice

Compute a cheap sample from roster length and its first,
middle and last rows; examine at most four candidate full
lists per object. Share only on exact ordered equality.
Avoid allocating the table for fewer than two sufficiently
large rosters; preserve ordinary payloads when no match
exists. This is an encoding experiment, not a change to
the native endpoint or a storage format.

Use capture-based CMake and curl versions with exact aliases,
distinct releases, mixed rosters, partial overlap, many
unique tiny entries, and a same-sample/unequal control.
Compare alternated duplicate stock arms and require exact
reconstruction in all cases.

All 162 arms reconstructed exactly. The 12-alias control
used 739,463→62,581 bytes (the grouped render's median
was ~0.20 ms vs 1.58–2.25 ms); the mixed layout used
326,123→163,421 bytes. Distinct real release rosters
stayed at 163,121 bytes and ran slower in the grouped
encoder (~0.35 vs 0.28–0.30 ms). The near-equal control
made 118 checks over 32 rows but shared none; tiny unique
rows bypassed the map. These are warm encoder measurements,
not end-to-end native savings or suitability for default.
