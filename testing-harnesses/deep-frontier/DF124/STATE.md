# DF124 state

- Status: ACTIVE (even contributor; DF123 integrates, qualifies and publishes).
- Owner token: df124-0b38eeba80e0. Lease expires 2026-12-17T04:24:50Z (UTC), renewed by STATE commits.
- Baseline: research/next fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94 (DF121_DF122_INTEGRATED, newer than the
  planning snapshot 4b7e0994). DF122 READY and its pair COMPLETE: no recovery. DF123 claims the same pin.
- Latest verified checkpoint: client replay-safe requests (also v3 describe/negotiate), no-answer discovery,
  lost-commit reconcile (zeros3.go). Receipts in raw/: serve lifecycle A/B on dev (requests), synthetic and
  held-out (flask) stores; single-file fault matrix (dev); directory-sync fault matrix, A/A and A/B (held-out).
- Tests: zeros3_df124_test.go; focused -run set ok in normal and retire-all lanes (raw/tests/).
- Remaining: rerun candidate lab rows on the fixed build, README with interface notes for DF123,
  DF124_READY and lease release.
