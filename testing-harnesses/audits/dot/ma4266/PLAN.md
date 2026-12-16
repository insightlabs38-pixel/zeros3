# MA4266: validate every explicit layout but materialize only requested pages

MA4256 confirms direct padding reserve still processes roughly
292k actual pad values per wide recipe. For a valid nonempty partial
range only, retain every structural/role/count/varint/packed-extent
check but skip building explicit run and padding slices for page
segments that cannot intersect that range. Keep offsets, columns,
known dictionaries, stream positions, compression metadata and
digest checks intact. Whole, zero-sized and invalid-range requests
keep the established eager route, as do serialization and Expand.

Confirm the original error for an out-of-range malformed header
or truncated run/pad layout; skip materialization, not parsing.
Verify exact signed footer-only, narrow/data, cross-page, last-byte,
whole/zero and concurrent reads, both page versions and varied
codecs or known fallback. Compare prepared direct layouts with
original for all overlapping data. Measure isolated allocations
and process CPU against MA4244 before any production argument;
do not infer S3 time. Preserve one pristine producer stamp.
