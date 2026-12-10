# MA875: native SST construction metadata reuse was not the bottleneck
Four native fixtures, 144 exact construction operations, nine interleaved rounds with independently toggled reuse of the prevalidated table metadata (O) and encoder-verified recipe digests (D). Construction retained root SHA and member bytes and exact member order in every arm; sampled range bytes and full native reads matched originals. No up-front admission or checksum checks were removed.

| Fixture | O CPU / B | D CPU / B | O+D CPU / B |
|---|---:|---:|---:|
| wide raw | 1.051 / .983 | 1.009 / .979 | 1.057 / .962 |
| wide Snappy | .949 / .980 | .988 / .988 | .976 / .968 |
| LZ4HC control | 1.031 / .993 | 1.148 / .997 | 1.107 / .922 |
| source-derived curl | 1.020 / .997 | 1.015 / .998 | .999 / .987 |

Held: no stable construction CPU gain, modest allocation improvement relative to the checked native pipeline. Next target is the full restart-inference reread on tables with no early multirestart block. [MA880](../MA880/PLAN.md) uses the already-verified admission payload while preserving up-front budget/error precedence. No speculative code installed.
