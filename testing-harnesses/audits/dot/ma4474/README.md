# MA4474: pristine reader compatibility and physical cost
The MA4472 candidate wrote two genuine wide DuckDB Parquet files and a small inline control into a fresh ext4 store. An independently compiled pristine DF117/118 engine opened that store. In ordinary and race, all 176 signed range responses used its structural path and matched the file bytes, the three signed whole responses were exact, and deep verification passed. The small object reproduction emitted the exact stock recipe digest.

| Full fixture store | Logical file bytes | Allocated bytes |
|---|---:|---:|
| Pristine writer | 42,957,916 | 42,999,808 |
| Split writer | 43,501,966 | 43,544,576 |
| Difference | +544,050 | +544,768 |

The physical comparison is +1.27% on this fixture and includes other store state. It is not an expected per-object overhead for arbitrary workloads. Both physical totals repeated identically with the race reader/writer. No new reader type, CDN or remote throughput claim. Whole/read-amplification follow-up in MA4476.
