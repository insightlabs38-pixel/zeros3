# MA4176: bound cold Parquet footer reconstruction without a format change

MA4162's actual wide Parquet footers make the simulated unused-column
setup gain much smaller: the reader still fetches, authenticates and
allocates an entire footer component when an HTTP range needs its last
8 bytes. Only cut true footer spans into independent existing frame
components (16/64KiB), keeping every other span and replay unchanged.
Measure verified source payload, fetched components, on-disk allocation,
native direct reconstruction and separate signed range/whole responses.
Include head, beginning/middle/end of footer, one page and the entire
footer to expose the tradeoff and false positives. Do not change format,
shipping defaults or selection. The actual wide files are generated
DuckDB holdouts, not a statement about production schema distribution.

[Apache Parquet's format](https://parquet.apache.org/docs/file-format/) defines
the tail length and file metadata layout. [Arrow Rust's metadata reader](https://apache.googlesource.com/arrow-rs/+/07ec038b6ab704e25f29c96963222406577c8806/parquet/src/file/metadata/reader.rs)
uses an 8-byte first request without a prefetch hint; also check the second
footer-body request and 16/64KiB suffix prefetch controls. These sizes are
experimental hints, not an Arrow or product default.
[DataFusion's metadata cache discussion](https://datafusion.apache.org/blog/2025/08/15/external-parquet-indexes/)
motivates keeping cold and cached application behaviors separate.

A separate minimal arm leaves the entire footer body in one frame and
inlines only the 8-byte trailer using the existing literal form. It may
avoid almost all of the trailer-only work without introducing many small
components or increasing full-footer reconstruction calls. Compare this
arm against arbitrary 16/64KiB splitting rather than assuming they add.
