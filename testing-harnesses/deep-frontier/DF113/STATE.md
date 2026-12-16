# DF113 state

- Owner token: df113-a9e504b776c1 (DF113 odd integrator and sole publisher; DF112 even contributor).
- Baseline: research/next aad58753eed8bee18da5e77d9fccb7a55d18a853 (DF110_COMPLETE DF111_COMPLETE DF110_DF111_INTEGRATED).
- Lease: active, expires 2026-12-16T03:35:00Z (UTC).
- Last checkpoint: repeated (nested) columns native (recipe flag 0x20, level symbols rep*(MaxDef+1)+def, store
  fence "pqext" also covering fragment directories); d-papers archive 44.0 -> 34.4 MB (raw/nested).
- Corpora: dev authentic d-blogs, d-posts, d-papers (hub-stats daily), d-contents (open-llm-leaderboard); generated
  g-blogs-<writer> (pyarrow zstd/lz4/brotli/plain/v2/delta/bss, polars, duckdb snappy/zstd). Held-out, named before
  any held-out measurement: h-issues (open-source-metrics/issues, 5 keys x 5 commits); hg-issues-duck-zstd and
  hg-issues-polars (generated from h-issues).
- Interfaces with DF112: DF113 owns repPQ*/Parquet range execution and a Parquet dictionary/state reuse inside the
  decoder; no Parquet-specific parsed-recipe cache (DF112 owns the shared recipe cache). DF113 tests DF112's
  long-range component layer on Parquet value streams (authorsData-type scattered edits) once it is published.
- Remaining work: C Parquet recipe parse through DF112's repDerivedOf at integration (22% of a 4K read);
  A/B held-out cost map, DELTA_BINARY_PACKED; D lifecycle; integrate DF112_READY; gates; publish.
