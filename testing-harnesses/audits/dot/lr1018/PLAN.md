# LR1018: hold the writer constant; upgrade the actual query client

[DuckDB's Nov 20 v2.0.1 release](https://github.com/duckdb/duckdb/releases/tag/v2.0.1)
is the comparative reader, not a change to the native writer or fixtures.
Hash-pin the Python wheel. Repeat LR1012's real file-interface trace
under all three prefetch profiles and six queries on both immutable
DuckDB 1.4.2 outputs. Demand identical SQL output hashes; compare bytes,
request boundaries, and exact modeled footer frame demands under both
readers, with no borrowed latency results. Keep each reader independently
reproducible, so a new-client failure cannot discard the old evidence.

The [v2.0.1 reader](https://github.com/duckdb/duckdb/blob/v2.0.1/extension/parquet/parquet_reader.cpp#L235-L259)
also prefetches seekable local files by default. The "on" profile
clears the disable flag and invokes the older all-files setting only
when that reader actually exposes it. Do not assume equal traces
merely because footer-size estimation constants have not changed.
