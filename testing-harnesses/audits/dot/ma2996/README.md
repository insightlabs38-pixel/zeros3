# MA2996 · Direct exact counting on wide, heavily shared queries

Replacing a sorted list of all matched pairs with direct counts
preserves root identity semantics. A duplicate identity still
uses the first verified list and a lazy exact union of additions.
Multipart rows are sorted/compacted before assigning their own
ordinal. Manifest reads, validation, and physical order are unchanged.

On the same warmed ext4 fixture with 1,197 roots sharing 47 digests:
clustered allocation was 5.32→2.82 MB (paired 0.531×), CPU
0.445× (6/6), wall 0.396× (6/6); fragmented allocation was
5.57→3.06 MB (0.550×), CPU 0.492× (5/6), wall 0.425× (5/6).
Allocation improved in all 12 dense pairs. Wide rare and shared
one-digest lanes did not show reliable timing wins above A/A.
The result is tied to heavy sharing, not all reachability queries.

All 108 signed replies matched. Independent loose/packed,
format, damage, multipart and concurrent checks passed. The
explicit duplicate-root oracle used three different hit sets
under one root ID. This is a measured prototype. A clean patch
still needs race, architecture and a real-corpus holdout.
