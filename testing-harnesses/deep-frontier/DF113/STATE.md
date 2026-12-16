# DF113 state

- Owner token: df113-a9e504b776c1 (DF113 odd integrator and sole publisher; DF112 even contributor).
- Baseline: research/next aad58753eed8bee18da5e77d9fccb7a55d18a853 (DF110_COMPLETE DF111_COMPLETE DF110_DF111_INTEGRATED).
- Lease: active, expires 2026-12-16T03:05:00Z (UTC).
- Last checkpoint: fragment directories (241a57159); Parquet sparse-read price refit (rgReplayParquet, raw/read-refit):
  forced-rep 4K reads 15 ms -> 1.5 ms (d-papers), still ~14x a CDC read; selections unchanged.
- Corpora: dev authentic d-blogs, d-posts, d-papers (hub-stats daily), d-contents (open-llm-leaderboard); generated
  g-blogs-<writer> (pyarrow zstd/lz4/brotli/plain/v2/delta/bss, polars, duckdb snappy/zstd). Held-out, named before
  any held-out measurement: h-issues (open-source-metrics/issues, 5 keys x 5 commits); hg-issues-duck-zstd and
  hg-issues-polars (generated from h-issues).
- Interfaces with DF112: DF113 owns repPQ*/Parquet range execution and a Parquet dictionary/state reuse inside the
  decoder; no Parquet-specific parsed-recipe cache (DF112 owns the shared recipe cache). DF113 tests DF112's
  long-range component layer on Parquet value streams (authorsData-type scattered edits) once it is published.
- Remaining work: C Parquet recipe parse through DF112's repDerivedOf at integration (22% of a 4K read);
  A/B store-level cost maps (dev, then held-out), nested/repeated and DELTA_BINARY_PACKED coverage, Zstd explicit
  pages (pyarrow, polars, DuckDB all explicit); D lifecycle; integrate DF112_READY; gates; publish.
