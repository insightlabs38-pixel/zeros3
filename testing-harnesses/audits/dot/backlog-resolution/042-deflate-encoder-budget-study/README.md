# DF127 encoder search: conservative legacy budget and exact fast-path trial

Pinned DF127 `16e2c0091e15e3f84b175f8d3c3f247f2bf6212c`. Current decoder's long-chain search returns the old frontier candidates without walking every 3-byte hash chain. The encoder is still stock because its legacy work count is both a budget (determines admission/refusal) and an input to positive-work-price profile selection. Never replace that count with a cheaper metric in priced selection.

Initial lab instrumentation (code/bound-study.lab.patch) records old search work per unit and a conservative upper bound. An old uncached frontier search visits at most MaxChain candidates; each contributes at most max(final lmax, HashLen-1)+1 because the final longest match bounds all successful prefix comparisons, and a comparison shorter than the hash's minimum may still cost up to HashLen. The bound increments only on old actual chain-walk paths, not cache hits or short-end skips. This is a conservative certificate, not an exact work counter.

Actual compressed streams: pinned text gzip, public KiCad image gzip, six actual raw DEFLATE members of installed PDFBox JAR, and a distinct Go-written DEFLATE stream of pinned source. All 54 stream/profile combinations that were tried replayed exact bytes; no stock budget refusal. For five eligible fixed profiles plus Auto's relevant probes:

| profile | traced units | coarse certificate fits old budget |
|---|---:|---:|
| 0 | 618 | 618 |
| 1 | 618 | 148 |
| 7 | 618 | 618 |
| 9 | 618 | 618 |
| 10 | 618 | 618 |
| Auto profile 0 | 40 | 40 |
| Auto profile 1 | 347 | 59 |
| total | 3,477 | 2,719 |

No old work exceeded the calculated upper bound. This does not mean the budget can be removed; it shows a constructive proof direction. Tighten the bound using the number of inserted entries under the current 3-byte hash (including conservative pending suffix) capped at MaxChain; keep the old full unit fallback when the conservative budget is exceeded. Code/fast-study.lab.patch prototypes this for size-only selection, recording accelerated work separately from legacy-priced selection. If an accelerated unit errors or exceeds the bound, restores predictor accounting and reruns the full unit before anything is emitted.

First A/B pilot: all 63 combinations (including positive work-price controls) match entire encoded representation SHA-256 (skeleton, range index and length-framed unit bytes), and exactly reconstruct the original raw DEFLATE bytes. 3,477 fast units, zero fallbacks on these inputs. Positive work price used only stock and its observed legacy work matched exactly. Size-only diagnostic work differs where acceleration is used; the prototype does not change the price semantics.

The first per-unit fast version is not promising across normal workloads despite matching identity: KiCad fixed profile 1 424→955ms, profile 7 371→661ms, profile 0 609→774ms; Auto 877→860ms; actual Go source Auto 450→596ms. Single paired timing, no speedup claim. Rebuilding the long-chain state for every unit can cost more than skipping part of the walk. The follow-up prototype carries the same chain state only across contiguous sequential encoder units, reinitializing when gaps or incompatible profiles appear. Its exact and timing results will determine the disposition. Neither lab variant changes production code.

Follow-up contiguous sequential carry pilot (code/carry-study.lab.patch): again all 63 full representation identities match stock, all raw DEFLATE reconstruction exact. 3,475 accelerated units and two complete-unit fallbacks (Go source fixed profile 1), no output difference from the fallback. Positive work-price path remains stock. The more precise bound therefore provides real fallback behavior rather than trusting the absence of old failures.

Performance varies and was not an isolated multi-round qualification: fixed profile 1 on Go-writer source 1.044→0.532s, but KiCad profile 1 0.424→0.650s and Go-source Auto 0.450→1.153s; KiCad Auto 0.877→0.713s. Some runs overlap unrelated compile work, and accelerated size-only work diagnostics still differ. **Hold both native prototypes.** A correct conservative certificate is now demonstrated, but it does not justify a general fast encoder path. Next work: isolate probe versus selected-profile execution and sequential versus parallel contiguous batches, price the setup cost and fallback rate on actual workloads; only a selective policy with a clear prospective CPU gain and an explicit diagnostics contract would merit native adoption. The positive-work-price profile decision remains exact old work. No security or validation contract changed.

Reproduce each lab patch independently against the pinned root file. Use code/zeros3_backlog_repir_bound_test.go for the trace; code/zeros3_backlog_repir_fast_test.go plus the appropriate adapter (rename .go.txt to .go) for the full-representation A/B. Set ZEROS3_BACKLOG_GZIP and ZEROS3_BACKLOG_IR_SOURCE to the hashed fixtures. Other local asset locations are explicit in the test. No new production switch or full gate.
