# DF214 state

- Status: ACTIVE. Contributor slot 3 (DF212, DF213, DF214 to DF215, which integrates and publishes).
- Owner token: df214-7ee4e9d194c3. Lease until 2026-12-26T23:21:22Z.
- Baseline pin: research/next b1a0a2941f4ba044a4c4be6a3da3548758357cfb (DF208_DF209_DF210_DF211_INTEGRATED, all leases released), engine blob 13e90f420eedb4c0e3563f9919cbaf2fcf467ae9.
- Predecessor slot DF210: READY e85f4216, released, integrated at the pin. No recovery needed.
- Own slice: plain directories of data files (Parquet, Hive paths) whose retained versions are captures (DF179). An exact feed of files, partitions and schemas between two
  versions; verified, resumable fetches of a version or of the changes; and the versions published as snapshots of one Iceberg table, files by reference, each publication from the last.
  This is native to Iceberg. Tables that other engines wrote (closure, clone, export, import; command `table`) are DF215's and not touched.
- Allocated: section 16ze2, route `/_zeros3/v1/dataset`, discovery `dataset` 1, commands `zeros3 dataset changes|fetch|publish`, tests zeros3_df214_test.go. No store feature, format or journal record planned.
- Next: implementation, then tests with pyiceberg, DuckDB and Spark, held-out run, report.
