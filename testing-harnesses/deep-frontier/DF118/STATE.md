# DF118 state

- Status: ACTIVE (even contributor; DF117 integrates and publishes).
- Owner token: df118-49cab96d2d72. Lease expires 2026-12-16T17:37:35Z (UTC), renewed by STATE commits.
- Baseline: research/next 36c8ab2585206a0de010aad79f6c867dce2be12e (DF115_DF116_INTEGRATED, latest qualified
  publication). Same baseline as DF117 claim 338e7611 (confirmed).
- Latest verified checkpoint: C retirement-grace fix; A cost rule (REMOTE.json "cleaning", remoteCleanSelect);
  B online bundle hold (remoteBundleHold 24h default, arrival grouping online, open group only, free-space
  bound, idle wake via maintWakeAt; lab raw/lab-hold.jsonl: 60 passes 60 -> 5 PUTs, max 7.8 MB local).
  TestDF31RemoteCompaction pinned to hold 0 (its df31Converge expects same-pass offload). Focused native pass.
- Remaining: A native remote cost map and economic cleaner via existing candidate selection; B pending-cohort
  bundling and cleaning execution (local re-publication vs verified download/repack); C offload/retire/collect
  proof boundaries, multipart/clock-skew orphan grace; D held-out loopback A/B, faults, interface note, DF118_READY.
