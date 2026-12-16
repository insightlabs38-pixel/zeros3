# DF112 state

- Owner token: df112r-90ea398743ef (recovery owner, sequential DF112->DF113->DF114 assignment; prior token df112-c3728111f48b,
  lease expired 2026-12-16T03:46:52Z, its session idle since 02:53Z on a usage limit).
- Baseline: research/next aad58753eed8bee18da5e77d9fccb7a55d18a853 (DF110_COMPLETE DF111_COMPLETE DF110_DF111_INTEGRATED).
- Lease: active, expires 2026-12-16T07:29:48Z (UTC).
- Last checkpoint: ac723dad (SST rep read repricing). Restored unpushed raw/long-arm-l.tsv from the prior transcript;
  the prior owner's final focused set (230 s), targeted race (14.5 s) and lifecycle selection (17.2 s) passed on ac723dad.
- Remaining work: review diff (repDerivedOf, read-cache charge/lifetime, replay pricing, held-out rep9 vs controls);
  native component/recipe assessment of F38 arm L vs incumbent (SST restart groups, SQLite page/cell layout, recipe
  metadata); DF113 interface notes; README, IDEAS; DF112_READY; release lease.
