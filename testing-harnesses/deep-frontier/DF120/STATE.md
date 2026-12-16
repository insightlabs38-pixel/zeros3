# DF120 state

- Status: ACTIVE (even contributor; DF119 integrates and publishes).
- Owner token: df120-9891bd6c6552. Lease expires 2026-12-16T22:54:16Z (UTC), renewed by STATE commits.
- Baseline: research/next ad28b485ba392d39b0d001ebfde469ff54dc1ed3 (DF117_DF118_INTEGRATED, latest qualified
  publication). DF119 not yet claimed at claim time; DF119 to confirm the same baseline in its claim.
- Latest verified checkpoint: A manifest repair (raw/a-manifest.txt) committed; B presence-first repair with
  deep fallback and verify-driven second round (TestDF120RepairPresenceThenDeep); lab stores built under scratch
  (syn3 seed 3, redis/curl/nginx 30 versions, raw/build-*.jsonl); manifest placement measured (raw/placement.jsonl).
- Remaining: A lost/corrupt manifest and dependency repair correctness (reproduce F37 on baseline, port/rework);
  B repair execution duplicate-work removal at equal guarantee; C stable-tier redundancy economics (F37 stream
  coding revalidation, XOR/copies/coding, lifecycle); D native lifecycle, crash cuts, focused qualification,
  interface note, DF120_READY.
