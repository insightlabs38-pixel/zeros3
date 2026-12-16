# DF117 state

- Status: ACTIVE (odd integrator; partner DF118 remote object-level lifecycle/economics).
- Owner token: df117-cd8ae9bd4ed4. Lease expires 2026-12-16T17:38:10Z (UTC), renewed by STATE commits.
- Baseline: research/next 36c8ab2585206a0de010aad79f6c867dce2be12e (DF115_COMPLETE DF116_COMPLETE
  DF115_DF116_INTEGRATED). Proposed shared baseline for DF118 as well; no research/df118 existed at claim time.
- Latest verified checkpoint: full-scan observer refolds shared authority closures (TestDF117SharedAuthorityBaseTier
  vs slow oracle). Express lab: placement passes 2.1x pass CPU of graph-delta passes (scan 2.8 -> 8.7 s, classify 2.3 s).
- In progress: exact per-tier refcount projection inside the DF49 live graph (owners: manifests, bodies, reps).
- Remaining: A exact incremental tier targets / observer full-mark penalty (oracle, sparse+dense, graph-side
  summary); B reconstruction-locality placement vs incumbent with real read plans; C migration hysteresis/threshold
  vs fixed MaxLivePercent at matched writes; D lifecycle validation; DF117_READY; wait DF118_READY; integrate on
  research/df117-118-integration; fast + authority; publish.
