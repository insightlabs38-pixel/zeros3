# MA4110: parse the same Parquet/SST range recipe once

The native exact-byte range wrappers first join member IDs to the
serialized recipe, parse it to validate size, then parse it again
inside the decoder. Factor exact capacity after role validation
separately from using the already validated, typed range recipe.
Preserve limits, first-error behavior, charged work, exact ranges,
and independent full reconstruction; no persistent metadata cache.

Use the checked-in DF110/111 Parquet and actual SST writer outputs,
pinned by owner Git blob and byte SHA-256. Benchmark footer-sized,
partial-page and whole ranges; preserve exact ready and fallback
classification. Treat direct native representation reads separately
from later signed physical-store qualification.

Related systems: [Lance's format spec](https://lance.org/format/file/)
separates page-local reads from metadata placement. [RASK, FAST 2026](https://www.usenix.org/conference/fast26/presentation/zhao)
treats repeated range geometry as important to an index's memory
footprint. [RocksDB's index study](https://rocksdb.org/blog/2026/05/04/interpolation-search.html)
conditions shorter lookup on a measurable key distribution. None
reports byte-exact Parquet/SST replay latency for this wrapper.
Keep source read geometry unchanged before evaluating any new index.
