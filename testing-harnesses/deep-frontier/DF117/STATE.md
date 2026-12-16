# DF117 state

- Status: ACTIVE (odd integrator; partner DF118 remote object-level lifecycle/economics).
- Owner token: df117-cd8ae9bd4ed4. Lease expires 2026-12-16T18:54:35Z (UTC), renewed by STATE commits.
- Baseline: research/next 36c8ab2585206a0de010aad79f6c867dce2be12e (DF115_COMPLETE DF116_COMPLETE
  DF115_DF116_INTEGRATED). Agreed with DF118 (its claim 17368087 names the same baseline).
- Latest verified checkpoint: exact tier projection in the live graph (owners counted at effective tier; retier
  moves closures; transient overlay); placement passes use the delta mark. TestDF117GraphTiersMatchOracle: 35 delta
  marks + audits equal the slow oracle. Express: pass CPU 29.5 -> 19.7 s (no placement 13.8), mark 8.7 -> 2.8 s,
  same packs/moves. Observer fix for shared authority closures (TestDF117SharedAuthorityBaseTier).
- Incremental pack classification (placeCache, graph flipP; verified per pass in TestDF117PlacementLifecycle):
  express single run pass CPU 14.7 s, classify 1.9 -> 0.27 s. Pending: interleaved A/B, dense/large and
  structured/delta workloads.
- Next: B locality; C migration
  (express with placement keeps ~2x local bytes: 59 packs vs 6); D lifecycle; structured/delta lab.
- Remaining: A exact incremental tier targets / observer full-mark penalty (oracle, sparse+dense, graph-side
  summary); B reconstruction-locality placement vs incumbent with real read plans; C migration hysteresis/threshold
  vs fixed MaxLivePercent at matched writes; D lifecycle validation; DF117_READY; wait DF118_READY; integrate on
  research/df117-118-integration; fast + authority; publish.
