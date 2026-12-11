# LR484: actual four-key tiles, signed LIST and point GET

Use verified mark data to identify same-pack single-chunk partners, then emit each four-key manifest tile alongside its bodies. The experimental writer orders records after selecting compression context. Three clones of the same 2,400-object source (ordinary, full manifest-first, four-key tile) used identical total pack bytes and passed deep verification. All 27 timed signed LISTs and 5,376 signed point reads matched.

| Layout | Bounded LIST windows | Signed LIST median | Same 4 KiB file-page starts (800 point holdouts) |
|---|---:|---:|---:|
| Ordinary | gate off | 2.24 ms | 528 |
| Full ranked | 9 | 1.81 ms (7/9) | 0 |
| Four-key tiles | 252 | 1.95 ms (9/9) | 581 |

Warm point timings were mixed. Four-key random whole GET median round p95 rose 226→294 µs (2/7 faster), while sequential whole went 240→219 µs (3/7). Do not infer a point win merely from nearby file offsets. The placement recovered much of the LIST benefit without the worst distance penalty, but still no default recommendation. Next validate the 4 KiB byte-budget geometry with actual encoded lengths and account for writer CPU before cold/point qualifications.

Companion correction: LR483's stock point-page counts are 2,881/2,879. The 4 KiB model's counts are 2,882/2,884 (+1/+5), not exactly equal.
