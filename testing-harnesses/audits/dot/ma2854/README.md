# MA2854 — Address persisted locator bind accounts by inventory ordinal

Compared stock binding against a contiguous account array on 4,096
actual immutable V2 packs. Seven AB/BA pairs per lane, four native binds
per arm. Both arms returned the same covered pack order, run binding
ordinals, paths, dropped rows, and uncovered order, including missing
files and duplicate inventory keys with a stale path.

| Run coverage | Already validated identities | Fresh identities |
|---|---:|---:|
| 4,096/4,096 | 0.819× CPU / 0.743× allocation | 0.846× CPU / 0.829× allocation |
| 128/4,096 | 0.960× CPU / 1.048× allocation | 0.958× CPU / 1.045× allocation |
| 0/4,096 | 1.369× CPU / 1.090× allocation | 1.233× CPU / 1.090× allocation |

Dense warm CPU improved all seven pairs, fresh six; sparse won only
four of seven. Do not adopt the unguarded array. [MA2855](../ma2855/README.md)
tested the no-run shortcut independently; [MA2857](../ma2857/PLAN.md)
prices directory routing against stock and against this ordinal array.
Numbers are for binding, not full store startup.
