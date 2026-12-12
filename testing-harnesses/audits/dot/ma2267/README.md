# MA2267: Combined exact sketch patch on integrated DF82/DF83
Apply with zero fuzz to `0796cc9ed88035b0f0ab2eb330faddd6a65dd936`
(engine Git blob `649a7525f33c60466fbab33a24e5dac106814c97`); result
`b3377e7dcc423421decf3022df4af989a4b695e5`. This single patch combines
MA2249's contiguous-window streaming and MA2259's in-memory single
partition path. No zero-tile heuristic, fused loop or format change.

| Native release family | Streaming CPU | Streaming + second fingerprint CPU | Inline member CPU | Inline alloc bytes |
|--|--:|--:|--:|--:|
| nginx | 0.639× | 0.774× | 0.878× | 0.727× |
| zstd | 0.722× | 0.809× | 0.827× | 0.716× |
| curl | 0.703× | 0.774× | 0.867× | 0.687× |

Five paired process CPU runs per family and extractor. All 90
measurements preserved the same metadata, alongside the separate
boundary/short-read and in-memory partition equality cases. Both upstream
graph representation roots and preset-first coding checks passed as part
of the new-pin focus suite. Linux builds, producer and race receipts are
included. Do not equate these extractor times with whole index build or
optimizer speed; see MA2258 for the prior index-source controls.
