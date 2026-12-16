# MA4288: borrow only verified direct opaque page bytes

A distinct copy, not an authentication shortcut. The source still
performs its normal size and integrity checks. A typed Parquet opaque
range may use a stable, read-only direct chunk for its immediate
writer; descriptors, memory overlays and other sources keep the
original full getter. The test keeps the same two Size checks to
factor only the duplication.

On the real medium DuckDB layout, one 98,489-byte direct opaque
payload: eight signed 4 KiB ranges per arm used 4.49 → 3.36 MB
allocated, about 25% less. Native elapsed median 3.68 → 3.00 ms,
eight of eight pairs. The 2,009-byte Arrow direct control changed
allocation by less than 1%; the 393,825-byte multi-chunk DuckDB
virtual control never borrowed and was allocation-neutral. Results
cover local signed requests, not external latency or a source-I/O cut.

Exact direct/descriptor source demand, signed bytes and read-after
source cleanup under ordinary and race: 48 and 6 signed observations
plus shape controls. This is still a factor experiment. A clean
composed cross-build must preserve immediate read-only writer scope,
borrow condition and the virtual fallback.
