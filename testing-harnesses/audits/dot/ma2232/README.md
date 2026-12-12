# MA2232: Confirm sparse protected-manifest lookup on release histories

Pinned nginx and zstd release tar streams, multiple current/history roots, cold packs with external manifests and real persisted locators. Each fixture planned 12 packs and kept the same zero metadata packs in every exact comparison. All 36 dry reports, cohort digests and membership order match.

| Fixture | Persisted locator | Paired allocated bytes | Paired planning wall | Wall wins |
|---|---|---:|---:|---:|
| nginx | 1 run, 224 rows, 0 resident | 0.498× | 0.749× | 8/9 |
| zstd | 1 run, 592 rows, 10 resident | 0.603× | 0.786× | 7/9 |

The allocation result held 9/9 in each. The locator's exported RowsRead and RowBatches counters did not change; do not infer proportional physical disk I/O savings from this experiment. The exact dry-plan treatment is the guarded metadata lookup already qualified in MA2228. Keep the resident, dense and graph-backed fallbacks.
