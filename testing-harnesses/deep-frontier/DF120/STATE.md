# DF120 state

- Status: ACTIVE (even contributor; DF119 integrates and publishes).
- Owner token: df120-9035b30b4e01 (recovery). Lease expires 2026-12-17T00:04:29Z (UTC), renewed by STATE commits.
- Recovered from: df120-9891bd6c6552, lease expired 2026-12-16T22:54:16Z without renewal; its run stopped at a
  usage limit (no later push, no other recovery seen at takeover). Its unpushed work was a one-line ab.sh change
  (reader flag from READER) and A/B results printed in its transcript; both are re-run here, not copied.
- Baseline: research/next ad28b485ba392d39b0d001ebfde469ff54dc1ed3 (DF117_DF118_INTEGRATED), unchanged.
- Latest verified checkpoint: 0f5df777 (A manifest repair by recorded digest, raw/a-manifest.txt; B presence-first
  repair with deep fallback and verify-driven second round).
- Remaining: B one publish barrier per bulk repair batch (crash cuts), interleaved A/B on syn3 and real
  redis/curl/nginx packs:1 plus first-verified-read, raw receipts; C stable-tier economics on current pack
  distributions (F37 stream coding and size-aware revalidation, range-only repair, pack lifecycle), conclusion
  and model kept separate; D focused tests, README, IDEAS, interface note for DF119, DF120_READY, lease release.
