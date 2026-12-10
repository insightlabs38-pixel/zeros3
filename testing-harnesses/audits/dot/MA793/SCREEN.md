# MA793: Explicit proof units for small read-only SST Zstd blocks

Scope is bounded short reads inside existing native SSTs. The read path does not need the model-generated recipe it discards, but still decodes, validates and exactly reconstructs the compressed bytes using explicit units. Configured decode/IR limits remain checked and failure falls back. Analysis/encoder callers and their canonical recipe stay on the original mode. This is not a shortcut around input validation.

| Pinned full table scan | Explicit-only CPU / bytes | Explicit+bounded buffer CPU / bytes |
|---|---:|---:|
| RocksDB Zstd | 0.369 / 0.265 | 0.124 / 0.104 |
| Pebble Zstd | 0.201 / 0.069 | 0.161 / 0.051 |

All full Zstd allocation and CPU contrasts improved in all nine alternating arms; 22 actual opens plus scans per arm. Input fixtures and exact metadata, checked key/value rows and separate recipe round trips matched; path usage was counted. LZ4 did not enter the proof mode and was neutral in allocated bytes; control CPU was noisy. The source change now proceeds to standalone qualification after MA787. These are warm native table-scan results, not general Zstd decoder throughput or signed service performance.
