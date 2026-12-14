# MA3011 · Skip unused shared rows, but hold broad default

Changes-only export rechecked all manifest identities as
before but omitted the shared-result array it never consumes.
Sparse and unchanged 8,192-object exports each allocated
~1.75 MB less, every pair. Equivalent paired ratios were
0.960 and 0.923. Dense savings were ~0.32 MB (0.995×).

Unchanged and sparse timing tracked A/A. Dense CPU was
1.141× versus A/A 1.055×, with just one faster candidate pair;
wall showed a similar direction. The change did not add
validation or I/O, but this test did not separate timing cause.
All 54 byte streams/stats and packed full/delta lifecycle and
restore checks matched. Hold unconditionally skipping the
array; MA3012 tests a sparse-only guard with a dense control.
