# MA4270: avoid entire opaque Parquet page copies on contained reads

For a nonempty request slice wholly in the inline page header or the
payload, return a slice directly after the usual authenticated component
getter and exact-length check. Do not skip the getter for header-only
requests. Crossing, whole-page and empty ranges retain the same copy and
single-write behavior. Format bytes, source counts and component order
are unchanged.

Two fixtures carry actual opaque nested pages: Arrow's pinned 2,009-byte
largest opaque payload and DuckDB's independently generated 393,825-byte
payload. Large-page contained ranges allocated 19,294,464 → 26,880
bytes across 48 isolated calls (about 402 KB → 560 B per call); the
small fixture 125,184 → 26,880. Both contained classes won all six
elapsed pairs on each fixture. Crossing allocation was unchanged and
timing mixed. These are in-memory component replay measurements,
not source-byte or signed latency savings.

Both fixtures hit the typed signed path for 10 exact ranges each, under
normal/race. Across 48 differential cases per fixture, output, component
IDs/calls/bytes, write sizes, error behavior and getter-before-header
ordering match stock. One pristine producer stamp, both Linux builds,
and exact patch forward/inverse. MA4284 separately tests a bounded
clipped crossing; do not stack overlapping patch files.
