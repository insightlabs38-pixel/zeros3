# MA3622: hold history map-header reuse
The input map is explicitly request-private; its original
pointer slices remain read-only. Entire ordered plan, counts
and actual scoped archive histories after prune/reopen are
exact, normal/race. Per-key descriptor array removal saves
393,216 bytes on 16,384 keys (in each of five A/A pairs).
But all-protected planning slows from 3.40–3.57 ms to 4.47 ms
even though nothing needed output; mixed controls do not
clear the cost. Do not use the map replacement by default.
MA3642 tests lazy descriptors and an exact all-protected
count proof instead of needless map writes.
