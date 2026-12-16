# MA4304: compose the verified Parquet scoped parser and opaque read path

MA4266 (with signed MA4282 results) and MA4294 each touch the typed
Parquet range entry. Mechanically stacking their patches loses one
range path. Rebuild exactly from the pinned owner, splice their
nonoverlapping decoder/immutable member changes, and explicitly use
the scoped parser with the contained/clipped verified opaque reader.
One pristine producer stamp, no serialized representation change.

Retain exact/race proof from both parents and a real mixed DuckDB
fixture with many explicit scalar layouts and repeated opaque pages
in the same file. Include a signed range crossing the entry from a
decoded scalar page into a nested opaque page, metadata-only, sparse
typed, whole and alternate-codec controls. Compare source hashes,
counts and byte output. Both Linux builds and exact inverse. Do not
add the independently measured isolated speedups or change defaults.
