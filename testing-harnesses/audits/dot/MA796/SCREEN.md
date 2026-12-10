# MA796: Bound extra short Zstd history capacity — screen passed

After MA793's already short guarded SST proof path, a known small decoded size caps spare history capacity during both parse and exact proof replay. It does not alter the allowed Zstd window, decoded limits, bytes actually required, verification, or the original fallback. Exact native rows, indexes and separately rebuilt compressed recipes matched. No persistent format change.

| Native full scan over MA793 | CPU | Allocated bytes |
|---|---:|---:|
| RocksDB Zstd | 0.353 | 0.214 |
| Pebble Zstd | 0.291 | 0.094 |
| LZ4/LZ4HC controls | variable | 1.000 |

All nine Zstd pairs improved in both metrics. LZ4 had no altered path. These are warm pinned native table-scan numbers, not heap ceiling, general decoder, or service latency claims. Qualifying the clean add-on to MA793; no deployment or combined speed claim.
