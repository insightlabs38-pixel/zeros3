# LR1012: real DuckDB query read geometry, separately priced

[Oasis, PVLDB 20(3), §5.2.1](https://www.vldb.org/pvldb/vol20/p941-dann.pdf)
still binds by loading the footer before dispatching projected data to its
hardware datapath. The [Apache modular footer draft, #623](https://github.com/apache/parquet-format/pull/623)
separates directory, placement and statistics streams; the PR was still open
and had a Dec 15 design discussion. This is not the current PAR1 wire
contract. The [Apache Doris scanner design](https://apache.googlesource.com/doris/+/cd0efa38f7224acbe83ebee03b99535fdfb3b6dc/docs/file-scanner-v2-parquet-scan-design.md)
also separates file-footer cache from projected-page cache.

Take the exact, already-pinned MA4204 PAR1 files and capture actual DuckDB 1.4.2
read/seek ranges through its registered fsspec file adapter. Compare to local
scalar query results for projection, predicate, metadata only and dense scans.
Then replay the same file-interface trace over isolated footer placements:
unsplit, inline trailer, start/end-aligned 16/64 KiB. Independently count the
cold per-request total and ideal union. A 64 KiB signed suffix may favor
alignment even if a real reader instead requests the entire footer. The
trace is not HTTP or ZeroS3 traffic; the replay holds recipe/data reads constant
and ignores frame headers, packing, request scheduling and decoder CPU.
No PAR3 parser or changes to externally supplied Parquet bytes.

The [pinned DuckDB reader source](https://github.com/duckdb/duckdb/blob/v1.4.2/extension/parquet/parquet_reader.cpp#L95-L124)
first requests 8 bytes, or a 16–256 KiB estimated suffix when client
prefetch is eligible, then the real footer if the estimate is short.
Factor default, forced-off and forced-on client prefetch on the same
fsspec adapter so its local/remote classification is not an assumption.
