# MA3391: flatten part-pointer allocations under the reachability lock

DF104 avoids copying empty multipart sessions, but still allocates
a pointer slice per populated upload. Its existing count pass can
also total parts and allocate one temporary capped slab. Test stable
membership, sorting isolation, no pin to the live mutable map, and
whether full-capture lifetime makes a slab safe. Keep iteration and
per-part verification unchanged. Price 65,536 empty/sparse/dense
sessions with exact controls; test real multipart and reachability
ordinary/race. Allocations under one lock, not whole-GC speed.

MA3240 already isolated decode/format/allocation work in the
no-observer multipart merge. Do not count that as a new discovery
or combine it here; this trial touches roster capture only.

## Result
Exact native multipart/reachability controls and focused race passed.
At 65,536 sessions the one-part dense roster used 65,537→2
allocations (same 5.24 MB); sparse stayed close in bytes and
9,364→2 allocation calls. Empty controls allocate zero either way.
Dense four-part medians moved 28.7→33.1 ms despite the reduction
in allocation calls; one-part dense was 44.3→36.6 ms. Held as a
blanket change. If revisited, isolate a genuine singleton-heavy
roster and retain the existing multi-part path; measure the
writer waiting behind the same lock, not only isolated CPU.
