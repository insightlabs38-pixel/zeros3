# MA33 | Exact DEFLATE parse and replay
**Verdict: EFFECTIVE for streaming parse and the generic exact writer.** Use [core.patch](patches/core.patch) on tested DF37 `d168103a` and revalidate at a new engine tip. Reviewed `zeros3.go` 64300–65827. No new data format, codec policy, or weakened verification.

| Test phase | Five-pair CPU change | Allocated bytes/op before → after |
|---|---:|---:|
| Stream parse, curl | −14.3%, 3/5 faster | 795,640 → 303,664 |
| Stream parse, Lua | −9.1%, 4/5 faster | 153,720 → 120,072 |
| Stream parse, nginx holdout | −17.2%, 5/5 faster | 327,824 → 168,000 |
| Exact writer, Lua / nginx | −23.1% / −22.9%, 5/5 both | unchanged |
| Whole native encoder, Lua / nginx | −0.9% / −6.2%, 3/5 both | 2,809,960 → 2,776,320 / 5,942,432 → 5,782,624 |

- Wrapped copy seeds the period once, preserves ring ownership and falls back for short matches. Dynamic Huffman tables reuse scratch private to one parser, which accounts for most of the reduced allocation. The generic writer joins a checked match's bit fields only if no threshold flush would split the original calls; ordinary flush boundaries and two injected sink errors matched stock.
- All 60 cross-binary receipts agreed on exact compressed and plaintext bytes, native stored units/recipe and seek-index data, and writer traces. The wider contiguous-copy alternative failed the separate nginx memory-parse gate (+10.1% CPU, four of five slower) and is not recommended. Bulk reader and tail allocation remain unselected, with code and negative results preserved.
- Signed archived and translated routes, reopened native stores, and exact CPU/ownership checks are documented in [qualification](QUALIFICATION.md). Encoded representation bytes were identical; results above are phase-local CPU and heap activity, not physical bytes saved. Native filtered tests and a stand-alone standard-library build passed.
- Short profiles attribute **56–60% of flat encoder samples to match candidate search**. That is why micro-level speedups do not imply a comparable whole-encoder improvement. Next: exact predictor search, preserving candidate order, caps, tie-breaks and stored bytes.

[Method](METHOD.md) · [Evidence and negative controls](RESULTS.md) · [Reproduction](REPRODUCE.md) · [Frozen comparison](HOLDOUT.md).
