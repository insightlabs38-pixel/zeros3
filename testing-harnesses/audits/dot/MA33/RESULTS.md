# MA33 confirmation result to date

The frozen core is the ring copy, per-parser dynamic Huffman scratch, and flush-preserving fused output. It passed independent exact nginx, stock-matched writer flush/error tapes, and native archive round trip against the same independently inflated plaintext. The plus-contiguous arm produced exactly the same 60 identity receipt lines, but repeated a holdout memory-parse CPU regression (+10.08%, slower four of five); keep its code separately and do not bring it into the recommended core.

| Five paired process-CPU runs, core vs tested DF37 | Paired CPU | Allocated B/op |
|---|---:|---:|
| Streaming parser, curl | −14.32% (3/5) | 795,640 → 303,664 |
| Streaming parser, Lua | −9.14% (4/5) | 153,720 → 120,072 |
| Streaming parser, independent nginx | −17.24% (5/5) | 327,824 → 168,000 |
| Native exact bit writer, Lua | −23.06% (5/5) | 162,704 → 162,704 |
| Native exact bit writer, nginx | −22.86% (5/5) | 190,160 → 190,160 |
| Whole `repIREncodeStream`, Lua | −0.88% (3/5) | 2,809,960 → 2,776,320 |
| Whole `repIREncodeStream`, nginx | −6.21% (3/5) | 5,942,432 → 5,782,624 |

The streaming parser and bit writer wins are scoped. The whole native encoder spent most of its time beyond these primitives and the short paired tape does not demonstrate a general end-to-end CPU win. Memory parser's curl timing has large paired outliers; use its reproducible allocations rather than claiming its apparent CPU cut. On nginx, memory parser core was +2.47% CPU and allocations fell only 0.30%; there is no meaningful gain in that control. The packed units, skeleton/seek index, exact admitted wire, and deterministic writer callbacks are unchanged. No physical store saving is implied by heap allocation changes.

Isolation: table scratch accounts for almost all hot-path allocation decrease. Ring and fused writer do not change owned buffer allocations. Wide eager-prefetch parity passed but has no stable production benefit, and tail sizing showed no repeatable archive allocation win; retain both as exploratory negatives. Very long RLE exercises large wrap/overlap effects, not an authentic throughput estimate. Shorter isolated wall-only screening had large unchanged-arm timing noise; the confirmation collected process CPU separately and reversed arm order.

Qualification completed: native signed archive and translated routes, race, valid-match fuzz and standalone are documented in QUALIFICATION.md. Review frozen method, code, source pins, early tape, and five paired results before adoption.
