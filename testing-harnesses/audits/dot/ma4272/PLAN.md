# MA4272: avoid a second CAS stat for each bounded structured component

Parquet/SST range and full readers ask for component length to enforce
their 32 MiB structured limit, then `repReadObject` immediately asks
the same source for the size again. Reuse the first stat for this
immutable content-addressed object, after applying the same cap and
before exactly the same declared size, general cap, short read and
digest checks. Do not change generic object gets, the decoder limits,
persistent bytes, CAS trust classification, or physical reads.

Use synthetic instrumented stable sources for error and call parity,
plus instrumented real native Parquet/SST roots and signed range/whole
bytes. Explicitly distinguish a duplicate Size callback, packed
metadata lookups, and actual loose-file stat costs. Test race and
cross-builds, no assumption of one fewer network request.
