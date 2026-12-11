# DF71/72: raw screening and dictionary training handoff

Base: engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`. Each patch is standalone unless marked experimental. Rebuild the generated source stamp after rebasing.

- [MA1442 raw-probe workspace](../MA1442/RESULT.md): qualified stage-probe allocation improvement; not an admission adjustment. To reproduce the three-arm test, include the [eager prototype](../MA1439/ma1439_reuse.go) as the alternate arm. MA1430 touches related sampler code, so do not assume both patches compose without requalification.
- [MA1438 space-bound study](../MA1438/RESULT.md): negative for any sampled capacity guarantee, with exact encoded lengths archived.
- [MA1441 lazy DEFLATE trial](../MA1441/RESULT.md): strong small-only savings, mixed-batch timing regression. Not a default.
- [MA1443 exact sample selection](../MA1443/RESULT.md): no candidate-list copies; no production change yet. Touches the same selector as MA1448; keep its validation separate.
- [MA1448 narrow hot COVER trainer](../MA1448/RESULT.md): qualified; smaller scratch, same physical pack blocks on four release panels. [LR498](../LR498/RESULT.md) and [MA1447](../MA1447/RESULT.md) cover release transfer and complete packs.
- [MA1444 dense table](../MA1444/RESULT.md), [MA1445 sparse table](../MA1445/RESULT.md), [MA1446 cold-stage proof](../MA1446/RESULT.md): exact experimental cold scratch replacements. Dense end-to-end speedup not established; sparse advantage has restricted input coverage.
- [LR499 suffixes](../LR499/RESULT.md): curl wins and a mixed-release loss; do not relax default admission.

- [MA1455 cold probe memo](../MA1455/RESULT.md): qualified exact reuse and allocation reduction, without rereading less or changing decisions.
- [MA1456 exact preset rescue](../MA1456/RESULT.md): reproducible bounded offline tradeoff, not a default or a staging change.

- [MA1472 bounded cold preset index scratch](../MA1472/RESULT.md): qualified standalone. Exact file/index validation remains; two scratch slots reduce temporary heap. The concurrent-flight and cache-admission variants remain experimental.
