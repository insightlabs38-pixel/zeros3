# MA71 phase A: do not rebuild verified member bindings on warm ranges

The actual kind-18 range decoder allocated 197,408 B for a 128-byte read
in a valid 3,072-frame raw plan. Caching validated member binding with the
parsed plan reduced this to 640 B, 20 to 11 allocations, with identical
281 logical source bytes, three calls and returned bytes. Both implementations
compiled the same five native plans plus the wide model; recipe and output
hashes agree, including the same 64 translated frames in each non-raw lane.
The difference is per-request heap, not archive compression.

Binding map retention must be charged. The guarded variant still caches the
parsed plan without the optional map at the old budget boundary. Guard and
stock both pass that exact lane. Next: test avoiding extra resident binding
on ordinary ordered representations, complete frame search/stitch/table
ablations and qualify cold/proof and compiler paths.
