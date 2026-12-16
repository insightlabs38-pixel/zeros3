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
