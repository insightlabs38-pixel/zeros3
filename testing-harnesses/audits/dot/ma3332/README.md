# MA3332: Wider real-store holdout for streaming prune plans

The exact MA3327 candidate ran on a second persisted checkpoint
with 3,072 keys, 192 later overwrites and 12,480 historical rows.
All six full plans and 54 samples matched ordered selections
and internal metadata. Median of three native planning pairs:

| Selection | Stock / repeat | Streaming | Allocated stock → streaming |
|---|---:|---:|---:|
| None | 3.49 / 3.23 ms | 2.37 ms | 4.71 → 4.06 MB |
| 192 sparse | 3.04 / 3.28 ms | 2.32 ms | 4.74 → 4.12 MB |
| 12,480 dense | 3.76 / 3.39 ms | 2.82 ms | 6.41 → 6.16 MB |
| 9,408 age | 5.13 / 3.53 ms | 3.08 ms | 6.00 → 5.74 MB |

Point results match and still take stock. Tiny absent-bucket
timings were noisy; the real plan stays empty. No checkpoint
apply or disk-speed inference from this preparation measurement.
[MA3327](../ma3327/README.md) separately passed race and a native
capture cut; [MA3333](../ma3333/PLAN.md) qualifies a clean patch.

[Exact normal receipt](raw/focus.log)
