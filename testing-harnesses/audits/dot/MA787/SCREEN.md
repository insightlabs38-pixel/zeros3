# MA787: Existing SST read path no longer needs discarded LZ4 descriptions

Exact DF63; candidate changes only read-only LZ4 decoding to count/bound but not retain sequence descriptions. The stock full sequence mode still processes and rebuilds recipes byte-for-byte under both switches. Actual SST opens, checksum-backed data-block reads, decode and exact key-value walks over two pinned RocksDB assets. Zstd is unchanged.

| Native table | Data rows / LZ4 blocks | CPU | Allocated bytes | Allocations |
|---|---:|---:|---:|---:|
| RocksDB LZ4 | 600 / 74 | 0.436 | 0.244 | 0.602 |
| RocksDB LZ4HC | 600 / 75 | 0.417 | 0.224 | 0.598 |
| RocksDB Zstd control | 31 / 0 | 0.964 (noisy) | 1.000 | 1.000 |

Nine interleaved trials at 34 actual table scans per arm on Go 1.27 Linux amd64. The two LZ4 allocation and CPU wins held 9/9. This is a native table scan, not a signed-service throughput or full-store workload. Clean production-scope patch and qualification are pending, including exact producer revalidation.
