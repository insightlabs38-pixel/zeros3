# DF50 audit ideas: status after MA493
This is a scoped supplement, not a replacement for the historical campaign idea ledger.

| ID | Signal, upside, smallest useful next experiment | Status / caveat |
|---|---|---|
| DF50-PQ-IMMUTABLE | LR257 found repeated exact headers in 99.6% of real uncompressed DuckDB headers but almost no recent reuse in Zstd. MA493 tests a single-slot parsed-metadata memo across physical native reads. | Active; no global state, no new wire field or reduced validation. GC profile and independent widths required. |
| DF50-PQ-NORMALIZE | Page header parse normalizes the entire Parquet limit struct per call, while recipe parse already holds normalized limits. Removing only redundant work from internally normalized callers is testable. | Deferred until MA494 CPU samples justify it. Text/page framing, defaults and custom caps must remain identical. |
| DF50-PQ-RAW-WRITE | Current range reconstructs a page and copies the overlap; when compNone, raw header/levels/values are already split. A bounded direct range materializer could avoid large page assembly. | Deferred until physical allocation evidence. Validate entire touched page first; preserve writer call/error behavior and page order. MA465 already optimizes whole-page assembly. |
| DF50-CLEAN-AGE | Prior sightings are absent in ingest misses and age did not improve write cost. A future label can help an isolated file-local workload but costs co-access; threshold delays trade peak slack and residence for peak savings. | LR254–LR258 negative for tested policies, do not repeat. Variant worth reopening only with independent fleet workloads where substantial expiry rewrites are measured and there is headroom. Do not collide with DF51 purge or physical placement. |
