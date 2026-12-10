# MA895: a table-local predictor gate protects the wide control and helps authentic SSTs
On pristine DF64, 189 complete native operations across nine shapes retained exact original recipe/root digests, byte-for-byte range/full behavior and ordered leaf digests. The first window has no incremental checks; the next window checks only after >=56 of 64 prior eligible blocks chose CPP15. Full equality and original priority always remain. Initial four complete development lanes were preserved. Two raw controls had provisional test-coverage guard errors because their native writer stored them uncompressed; reran just those controls and three new source-derived files, not the earlier completed lanes.

| Native source | Gated CPU ratio vs disabled | Gated blocks |
|---|---:|---:|
| generated wide Snappy | .974 | 0 |
| curl initial / held-out | .955 / .798 | 4,284 / 1,025 |
| jq initial / held-out | .913 / .839 | 114 / 798 |
| nginx initial / held-out | .865 / .907 | 423 / 2,025 |
| two native raw controls | 1.035 / 1.037 | 0 / 0 |

Sizing/allocations stayed essentially unchanged, as expected for exact comparison checkpoints. Holdout source-derived CPU was 9–20% lower; wide never entered the optimized search, and raw controls did not exercise it. These are rotated native constructions with ordinary test noise, not a universal claim. Prefer clean, per-table gating over the always-check MA893 variant as the next independent candidate to qualify in [MA898](../MA898/PLAN.md). No code stacked with MA892 or deployed.
