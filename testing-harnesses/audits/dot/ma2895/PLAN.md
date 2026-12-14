# MA2895 — Shorten legacy authority path construction without skipping refresh

DF91 leaves a legacy-file probe on normal grouped authority misses
for migration compatibility. Do not remove either refresh or cache
absence. Compute the same shard and full path in one digest encoding
and one filepath.Join instead. Price exact paths for relative and
normalized roots, and grouped/legacy/miss lookups on one native ext4
store. Repeat exact signed reads on all three lanes. No changes to
authority decisions, failed-closed fallbacks, group refresh, or format.
