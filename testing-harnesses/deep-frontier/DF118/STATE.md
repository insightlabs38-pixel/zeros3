# DF118 state

- Status: ACTIVE (even contributor; DF117 integrates and publishes).
- Owner token: df118-49cab96d2d72. Lease expires 2026-12-16T17:16:23Z (UTC), renewed by STATE commits.
- Baseline: research/next 36c8ab2585206a0de010aad79f6c867dce2be12e (DF115_DF116_INTEGRATED, latest qualified
  publication). DF117 not yet claimed at claim time; DF117 to confirm the same baseline in its claim.
- Latest verified checkpoint: C defect fixed: retiring a sidecar kept its offload mtime, so collect measured
  the grace from the offload, not the retirement (TestDF118RetireGraceFromRetirement fails on baseline, passes now).
- Remaining: A native remote cost map and economic cleaner via existing candidate selection; B pending-cohort
  bundling and cleaning execution (local re-publication vs verified download/repack); C offload/retire/collect
  proof boundaries, multipart/clock-skew orphan grace; D held-out loopback A/B, faults, interface note, DF118_READY.
