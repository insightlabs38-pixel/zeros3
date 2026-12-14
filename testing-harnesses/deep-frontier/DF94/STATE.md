# DF94 state

- Owner token: df94-28ae61ebaea3 (single sequential owner).
- Baseline: research/next 619728c8156c3cf814211c0eee9e356c83e35194 (DF92_COMPLETE DF93_COMPLETE DF92_DF93_INTEGRATED). Engine tree identical to the tested integration tree 7c9f1412 except three documentation/receipt commits (verified: diff touches DF92/DF93 docs and raw only). DF91_COMPLETE (9bbd2c9e), DF92/DF93 leases released.
- Qualification status of baseline: 7c9f1412 fast PASS (1991/292/0), authority PASS (retire-all 2203/282/0, native 109/11/0) per DF92/raw/integration-*.
- Lease: active, expires 2026-12-14T08:20:00Z.
- Checkpoint: C2 committed: locality>0 probe stride + exact diagonal memo in MatchLocal/matchWindow (A/B raw/ab1-stride-diag.tsv: CPU -13/-14/-13% dev/holdout/holdout2, objective +0.08/+0.009/-0.19%); F31 plan-source cap with re-read assertion; zeros3_df94_test.go; producer sums and source map regenerated; focused regression 109 pass/7 skip (raw/regression-c2.txt).
- C3 (pass-1 to pass-2 index retention): measured outcome-exact but a regression (raw/index-dup.txt); reverted, negative.
- C4 committed: windowed index build mixes anchors in the scan workers and inserts them in 64-anchor prefetched batches (identical table; blk48 CPU -6%, kub neutral; raw/windowed-build.tsv). Overlapping the insert with the scan was tried and rejected (in-pass contention). C2 on windowed kub: CPU neutral, phys -0.03% (raw/df84-kub-c2.txt). Focused regression 115 pass/7 skip (raw/regression-c4.txt).
- Remaining: compact table / union-build / cross-locality memo decisions (documented negatives), held-out confirmation of final candidate, docs, final qualification.
