# MA4358: one owner ordinal replaces per-object CAS credit maps

Compare the first *successful* owner per digest, preserving repeat
occurrences in that owner and not crediting later objects twice.
Exact intermediate stats in 4,096 simulated sequences and exact
signed native stats and payload readback, normal and race.

Isolated distinct-heavy: 13.98→6.99 MB and 41.44→22.67 ms process
CPU, all five paired wins. Repeats: 192→109 KB and 6.05→4.77 ms,
CPU four of five. Fully present was already zero allocations and
slower in four of five (0.54→0.62 ms). Keep this out of the default
until the all-present control is addressed. MA4370 tests the guard
on the newer owner. No whole-replication timing claim.
