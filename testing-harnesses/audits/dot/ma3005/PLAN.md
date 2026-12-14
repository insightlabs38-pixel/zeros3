# MA3005 · Replace strided sample with a bounded prefix witness

MA3003 saved planning allocations and CPU on official archives,
but LR833 found that a fixed stride can align with a periodic
duplicate. Inspect each initial prefix row through a 16 KiB
digest-prefix occupancy bitmap. It is a performance selector
only: no row is dropped without equality of its full digest
and length. Measure against the strided MA3003 candidate and
A/A, both on the existing archive/unique lanes and on
controlled periodic, moderate-repeat and late-shift streams.
