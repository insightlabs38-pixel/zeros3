# LR1074: interior absent-ID Bloom work, separate from min/max
Explicit on/off at the same 512-entry dictionary limit in genuine DuckDB
2.0.1. Trace-ID filters verified from Parquet metadata, with interior
domain checks, two positive and 32 missing-ID results per physical arm.
All 136 logical results exact.
- Arrival interior miss, median file-interface demand: 811,072 B without
  Bloom vs 72,304 B with it (13→11 reads). Positive wide lookup
  1.458→1.464 MB (11→18 reads). Two-day arrival encoded overhead
  ~20 KB (2,827,968→2,848,108), including 13,536 trace-filter bytes.
- Clustered interior miss: 77,733→65,616 B, both five reads. Positive
  lookup ~0.327 MB either way. Major negative benefit is when layout
  offers weak min/max rejection, not universal positive acceleration.
  This separates the effects LR1070's out-of-domain miss could not.
- [DuckDB's filter and metadata support](https://www.duckdb.org/2025/03/07/parquet-bloom-filters-in-duckdb)
  and [SpurDB's workload](https://github.com/onehouseinc/spurdb/blob/86e194132a2e473a09ed666f7546b9424641d6ae/docs/benchmarks.md)
  informed the experiment. No HTTP request, cloud billing or p95 claim.
