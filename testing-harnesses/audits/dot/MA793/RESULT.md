# MA793: Bounded read-only SST Zstd proof mode — qualified

Exact add-on to [MA787](../MA787/RESULT.md) on closed DF63. For short SST read blocks (compressed and declared decoded sizes <=64 KiB with ample existing IR limit), use explicit proof units and a bounded input buffer instead of allocating the optional match model. Keep the full codec parser, window/limits/checksum semantics and byte-for-byte compressed reconstruction proof. Fall back to the stock analyzer on any error or outside the guard. Encoding/analysis recipe path stays in its original mode.

[Native screen](SCREEN.md) across the two pinned RocksDB/Pebble files: CPU 0.124× / 0.161× and allocated bytes 0.104× / 0.051×. The no-model-only arm isolated most of the Pebble allocation gain separately from buffer sizing. LZ4 did not enter the path and was neutral in bytes. Exact row/index/recipe outcomes; no service throughput claim.

Three focused race tests passed: complete native SST fixture parity with exact reconstructed blocks, representation range reads, and producer identity. Canonical producer refresh changed the source stamp without changing per-kind sums. Zero-fuzz patch reapplication reproduced SHA-256 `c6a5f3b60a89e4e46fffdabeb606a35e3558bae4797796ec9a319dbaad2bad04`. No new disk format, service default or production merge.
