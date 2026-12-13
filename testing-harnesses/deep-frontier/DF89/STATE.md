# DF89 state

- Owner token: df89-1032385c405c
- Role: DF89 contributor (snapshots, version history and restoration frontier) and DF89/DF90 integrator (research/df89-90-integration). Partner: DF90 (research/df90, portable full/differential bundles).
- Baseline: research/next 7359d680a003548b6d5b30f6fac89a08353f1946 (DF88_COMPLETE).
- Interface note for DF90: DF89 keeps readSnapshotFrame/readSnapshotFrameStat/decodeStoredSnapshot semantics and the portable legacy frame bytes unchanged. DF89 adds an internal validated-catalog memo used by scheduled marks, list and summaries only (keyed by the SHA-256 of the exact stored bytes, pages re-read and re-authenticated); bundle export/import keep the full reader. Changes to snapshot publish/page layout will be announced here before landing.
- Lease: active, expires 2026-12-13T06:52:10Z.
- Status: active. Checkpoint: validated snapshot catalog memo implemented (scheduled marks, list, show summary); tests zeros3_df89_test.go. Next: interleaved A/B, restore pipeline, history plan/apply, paged publish.
- Remaining: cost map/profiles; capture/storage/lookup; history/prune; restore execution; tests; README/IDEAS; DF89_READY; integrate DF90_READY; final validation; publish.
