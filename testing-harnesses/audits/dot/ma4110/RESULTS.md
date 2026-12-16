# MA4110: duplicate range recipe parsing is measurable, not the Zstd bottleneck

Five of seven pinned writer outputs took the native structured path.
Pebble table v7 and the gzip Parquet input remained clean fallbacks in
normal and race. For all five native inputs, exact partial and whole
bytes, ready/fallback decisions, and charged work matched each arm.
Five rotated normal batches per arm. Table gives medians per batch.

| File | Stock MB | Pre-size only | Parse once only | Both | Both elapsed wins |
|---|---:|---:|---:|---:|---:|
| Brotli Parquet | 16.620 | 16.436 | 15.958 | 15.775 | 2/5 |
| LZ4 Parquet | 12.283 | 12.090 | 11.538 | 11.353 | 4/5 |
| RocksDB LZ4 SST | 3.624 | 3.559 | 3.223 | 3.085 | 4/5 |
| RocksDB Zstd SST | 80.547 | 80.474 | 80.516 | 80.443 | 3/5 |
| Nested Parquet | 1.277 | 1.238 | 1.182 | 1.144 | 2/5 |

Both reduce memory allocation in all five fixtures; timing does not
justify a generic speed claim. The tiny 6,059-byte Zstd SST still
allocates about 80 MB across one measured range batch. Test Zstd
replay reserves independently in [MA4140](../ma4140/PLAN.md) and keep
candidate reuse separate from any persistent recipe cache or format.
No cross-file serving, physical storage or network claims.
