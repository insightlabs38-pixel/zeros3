# MA4378: sparse retired pack slots explain report allocation

DF117/118 generated pack count/control model, preserving every
report field and order including open packs, stored-byte framing
and bitmap tails. Both phases pass. At 4,099 slots with 75%
marked gone, 25 iterations allocate 18.23→4.71 MB and process
CPU falls 27.21→4.59 ms (5/5 for sparse arm). At 25%, allocation
is 18.23→13.72 MB, CPU 21.46→13.87 ms (4/5).
No measurable allocation gain on zero-gone; guarded fallback
offers no allocation gain at 6%. These are generated reporting
costs, not physical reclamation, file I/O or deployment gains.
MA4382 tests the one-eighth guard with real store packs.
