# MA1335: durable prune savings hold on actual DF71 compact stores

All fixtures used the new ZMF4 writer in integrated DF71/72. The
comparison uses MA1332 and the checked-in predecessor's frame
builder, validation, history decode, removal and memo cleanup.
This avoids mistaking differences from the earlier DF69/70
experiments for a cross-revision speedup.

All 24 store copies grew identical whole journals, reopened with
identical surviving versions and current objects, and matched
the same prune accounting.

| Workload | Median allocated bytes | Median apply time |
|---|---:|---:|
| 768 keys / 34,560 IDs / six frames | 42,496,248 → 18,619,048 | 39.97 → 26.96 ms |
| 1,536 keys / 4,608 IDs / two frames | 9,804,256 → 5,954,208 | 12.31 → 10.34 ms |

In each workload all four timing pairs favored MA1332 on both
metrics. At the first-frame calibration hook the deep lane used
1,888,048 → 368,704 additional live bytes. These are paired
local checkpoints and supported current formats, not all deployments
or a blanket recommendation to change any default.
