# MA4270: avoid concatenating authenticated opaque Parquet pages for contained ranges

A representation read currently authenticates an opaque page component,
copies its entire payload behind the inline header, then clips the result.
Test writing the selected slice directly when a nonempty range is contained
entirely within the header or payload. Keep the full getter and its length
check before writing even header-only bytes. Cross-boundary, zero, and
general page reads preserve their old path and write boundaries. Direct
components cannot use trusted subranges in the current source reader:
`storeRepSource.ReadAt` uses whole `src.chunk` for direct IDs. No changed
integrity, on-disk format, read count or source-byte claim.

Run against a real mixed nested Parquet fixture (opaque repeated columns)
and an independent larger mixed-width fixture; include whole-page, cross,
header, payload, signed, fail-before-output, and writer-error controls.
Require exact output, component IDs/calls/bytes and write shape, normal,
race, fresh owner stamp and forward/inverse Linux builds.
