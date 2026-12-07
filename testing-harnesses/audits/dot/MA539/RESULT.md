# MA539: bulk resident-group copy is exact and faster for narrow HAR, not selected

Candidate 5098b0b982d54810691ccf25f6c9167cc02f5b704e930930fc4ddaefa4ce7299 above canonical MA524. Native group loading and the owned byte output gave identical values, next cursor state, fetch counts/bytes, and ordinary end-of-stream behavior in 216 writer-produced multi-group/node probes over six types. Native parallel replay and 17 unchanged producer identity witnesses passed. Seven real files, four spans, six alias-matched processes: **48,384 exact ranges**, no meaningful allocation-byte change.

- HAR16 and HAR128 4 KiB CPU fell **28.6% and 26.0%** on direct medians. Both mirrored alias comparisons were favorable (HAR16 0.72/0.86×, HAR128 0.62/0.77×). These related DuckDB cohorts are not two independent families.
- Wide HAR561 was near flat against aliases in 4/8 KiB; PyArrow plain 4 KiB was 1.04/0.96×. Independent-family CPU gate did not pass.
- Unchanged PyArrow Snappy 8 KiB controls were **2.10× and 1.12×** relative to aliases. Causes are not established. Held without target race/standalone rather than removing the outlier. Keep the exact kernel and reconsider moving dispatch outside page preparation if an independent fixed-width workload reproduces the gain.
