# MA791 — Size-known Zstd input buffering holds

The Zstd proof pipeline still parses, emits, and replays the same recipe byte for byte. Only the parser’s buffer size for a fully materialized SST block changed. Native table index/rows and reconstructed bytes were exact. Buffer sizing saved 16.1% allocated bytes on RocksDB Zstd and 1.8% on Pebble Zstd; the two LZ4 byte controls were neutral. Neither passed the stated two-fixture 20% gate. CPU was noisy. Do not port as a general Zstd fix.

The large remaining Pebble allocations warrant isolating match-model construction in the read-only proof path. [MA793](../MA793/PLAN.md) keeps the byte reconstruction proof and measures explicit proof units independently.