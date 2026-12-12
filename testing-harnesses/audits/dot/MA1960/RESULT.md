# MA1960: Fusing two region streams does not improve CPU here

Compare the stock B6 sketch and B7 scan, taking B6's outgoing
byte directly from the already-carried tail, and fusing both
rolls. Every sampled position, level and sketch matches across
ordinary 33 MiB files and short ReaderAt boundaries.

| Streaming fixture | Stock CPU ms | Remove ring | Fused traversal |
|---|---:|---:|---:|
| Compiler SSA | 622.54 | 671.24 | 653.12 |
| net/http | 649.36 | 662.92 | 703.44 |

Four rotated repeats. No measured allocation improvement.
Two separate loops remain faster on these controls, so do not
change the current streaming traversal. This does not affect
the separately qualified private workspace.
