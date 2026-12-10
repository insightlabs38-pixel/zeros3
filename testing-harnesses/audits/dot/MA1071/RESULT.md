# MA1071: trace avoidance on actual Parquet pages

Native page Analyze/Replay, not whole migration. Three pinned Arrow Parquet fixtures, 315 pages each. Decoded bytes, selected recipe IDs and per-page replay against the original compressed bytes all matched; a valid overlapping LZ4 trace control passed. 3 rounds with doubled unchanged manifests bracketed each comparison.

| Fixture | Candidate | Unchanged wall median | Candidate median | Allocated bytes (base → candidate) | Predictor hits / misses |
|---|---|---:|---:|---:|---:|
| Arrow LZ4_RAW | Guarded no-sequence default predictor | 8.28 ms | 6.35 ms | 10.13 → 7.07 MB | 301 / 0 |
| Arrow Brotli | Guarded command-free last-producer predictor | 89.2 ms | 93.0 ms | 24.99 → 23.82 MB | 301 / 0 |
| Arrow Brotli Q6 | Same | 121.9 ms | 126.3 ms | 405.17 → 406.60 MB | 287 / 7 |

The unrelated unchanged operation on the LZ4 fixture under Brotli-only mode took 6.50 ms; do not attribute a wall speedup here. The 30% LZ4 allocation drop is actionable and source attributable. Full combined mode retained that allocation benefit but did not support a wall gain. LZ4 bulk overlap alone was flat on this fixture. Preserve experiment; separately qualify LZ4 on file-wide migration, multiple proven producers and mixed producer transitions before recommending production.
