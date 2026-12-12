# MA2285: warm native pack staging control
Uses MA2283's reversible instrumentation and pinned DF82/83 engine `649a7525`. Stage a matching real pack once to warm the compressor pool, then measure one more stage without forcing collection between them. All 45 measured staged packs and all warmups matched whole-file SHA and per-codec distributions against their lane's stock bytes. Three rotated stock/candidate/stock rounds.

| Lane | Candidate/stock1 / candidate/stock2 allocated bytes | CPU |
|---|---:|---:|
| 768 preset | .870 / .870 | .808 / .963 |
| 192 ordinary DEFLATE parallel | .644 / .422 | 1.003 / 1.063 |
| mixed | .968 / .969 | 1.057 / 1.040 |
| 32 ordinary DEFLATE serial | 1.000 / 1.000 | 1.044 / .963 |
| 32 cold-native records | 1.000 / 1.000 | 1.174 / 1.288 |

Ratios are median of paired ratios; CPU is process user plus system. The parallel ordinary allocation ratio depends on pool and automatic GC behavior (stock/stocks sometimes created different writer counts). Preset avoids the unused template writer. Cold native writes native data but still trials DEFLATE to preserve the pricing bound, so it created the same number of writers in all arms. It showed a CPU regression in this short sample and needs more pairs before selection. This is not an end-to-end ingest or latency claim. Run from audit harness root: `bash ma2285/run.sh`.
