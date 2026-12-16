# LR1064: genuine recent telemetry-like read geometry
[SpurDB's pinned query methodology](https://github.com/onehouseinc/spurdb/blob/86e194132a2e473a09ed666f7546b9424641d6ae/docs/benchmarks.md)
and [table model](https://github.com/onehouseinc/spurdb/blob/86e194132a2e473a09ed666f7546b9424641d6ae/docs/storage-and-data-models.md)
motivated two UTC partitions, 28/89-row point queries, and narrow/full
projections. This is actual DuckDB 2.0.1 I/O on a deterministic small
representative Parquet schema, not SpurDB, Iceberg or the published latency.
- Both dates and both correct trace ID counts: full lookup demand
  ~1.455 MB arrival, ~0.867 MB sort-within-file, ~0.327 MB global daily
  cluster. Exact decoded logical outputs match an independent in-memory
  query in all 30 cases. Day-zero file read calls 14→12→8.
- Date-wide aggregates go the other way at the native file interface:
  ~0.682 MB arrival vs ~0.695 MB global cluster. Narrow/full projection
  bytes nearly equal on this small payload-heavy schema. Both-day
  encoded total 2.826 MB arrival vs 2.741 MB clustered. No full 43-column,
  refresh, remote cache or real cloud latency conclusion.
- Hold as a reader input. Next price range-partition stability under
  late spans rather than recommending global reclustering or copying
  a 250 GB benchmark. Run ./lr1064/run.sh with its hash-pinned dependency
  metadata; results are exact file-interface demand, not HTTP p95.
