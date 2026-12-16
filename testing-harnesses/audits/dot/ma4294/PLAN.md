# MA4294: clean compose clipped opaque output and verified direct view

MA4284 removes the oversized concatenation; MA4288 separately avoids
copying a stable authenticated direct component. Compose these on
one exact pinned DF110/111 baseline, without any experiment switches
or change to virtual descriptors. Keep declared length, caps, digest,
writer error, and single-write behavior. Returning a view is allowed
only to a synchronous read-only writer in this opaque Parquet path.

Validate exact signed ordinary/race across the DuckDB medium direct
and virtual large, and Arrow nested direct; compare the absolute
same source stats against original copy getters. Verify direct
identity actually borrows the stable bytes, virtual does not, both
stay immutable through source cleanup. Preserve clipped crossing
ordinary/race matrix and both Linux forward/inverse builds. Do not
mechanically stack patches or claim external service latency.
