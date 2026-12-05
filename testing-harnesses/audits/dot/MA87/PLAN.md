# MA87: Exact SST footer, metadata and recipe representation

Active, closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b. Contiguous zeros3.go 124266–125530 from table family/footer/read bounds through the SST Zstd adapter. Start from the already qualified MA86 same-wire composition in scratch; do not repeat its short-frame predictor work.

1. Measure the footer's duplicate suffix reads, bounded checksums and exact input/read errors. Preserve unsupported future formats and canonical family-dependent lengths.
2. Audit recipe allocation and varint structural validation. Test using already validated stored-member identities with the original recipe head; keep complete wire limits and every required digest verification, and compare record layout/bytes and malformed-count error classes.
3. Verify the current metadata path's duplicated block walk and restart map. Try a single validated representation of key/value/restart metadata with exact callback ownership/failure handling; no partial external publication on malformed input. Benchmark authenticated real RocksDB/Pebble data, plus uncompressed and short suffix reads, with exact output and signed native checks.
4. Check index/property/footer feature policy and per-table verification across large official/sourced fixtures. Log negative alternatives. Next MA88 begins at DF40 125531 (Parquet analysis), subject to seeing a newer explicitly closed revision.
