# DF101 state

- Owner token: df101-38c8a89682e7 (DF101 owner; pair-4 integrator and sole publisher; holds the pair coordination lease for research/df101-102-integration).
- Baseline (shared with DF102): research/next 5e63f63e392cd29ea519ed6fa4024cfd0423af98 (DF99_COMPLETE DF100_COMPLETE DF99_DF100_INTEGRATED; pair 3 closed, leases released).
- Lease: active, expires 2026-12-15T03:00:00Z (held for integration and publication).
- Status: DF101_READY. Frozen candidate engine: zeros3.go, zeros3_df101_test.go at this commit (D82-I2 loose packing with the hot-copy rule; source map and rgProducerSource regenerated, producer sums unchanged). Focused regression on it: raw/regression-*.txt (native and ZEROS3_G1_RETIRE_ALL=1 PASS), targeted race raw/race-targeted.txt.
- Remaining: integration 3d2b48fc (DF102_READY 4cb8a997 merged) under qualification: fast FAIL on 2 (TestDF92LooseInventoryConcurrentPublish, TestDF100PagedPublishWriters; isolation queued), combined regression PASS, authority running; then publish and release the lease.
