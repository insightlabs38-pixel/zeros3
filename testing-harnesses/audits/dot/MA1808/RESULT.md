# MA1808: combined, qualified publication and maintenance patches

Single reusable patch against DF79 `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1` (engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`). Apply this OR the prior independent patches, not both; it uses one regenerated source stamp and preserves producer output sums.

- MA1781: skip reconstructing directory keys when existing loose-CAS shard readiness already covers the whole batch.
- MA1792: recycle the unified-write CDC buffer only after its queued root commit has finished using all byte views.
- MA1806: stable bounded candidate ranking for offline and online count-capped repack, with exact existing priorities and fallback.
- MA1802: when both existing budgets are configured for eligible local raw maintenance, plan using staged raw bytes as well as charged source bytes; native hard bounds remain authoritative.

Combined zero-fuzz application, 10 focused tests, 9 race checks, Linux amd64/arm64 builds. Coverage jointly exercises local stale shard handling, publication barriers, conditional writer failures, actual partially live repack, maintenance selection and raw/encoded staging controls. The previous single-patch performance numbers are measured on their respective fixtures; this is a combined qualification, not a combined speed estimate. No projected pack reader, unknown-length policy, new settings, or disk-layout change.
