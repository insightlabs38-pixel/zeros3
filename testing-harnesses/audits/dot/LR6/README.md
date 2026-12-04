# LR6: adaptive native frame geometry under a hard authenticated read bound

**NEGATIVE_WITH_EVIDENCE for promotion.** [Five 2026 papers](SOURCES.md), four fixed-size controls, and two mixed layouts. The experiment uses Q1's unchanged native LZRC, Go DEFLATE level 6 and raw fallback. It builds authentic encoded frame bodies and checks them against SHA-256 in a trusted index. Actual frame payload bytes plus a fixed modeled directory are charged; this is a reference layout using native codecs, not a deployed ZeroS3 archive, signed server or network benchmark.

## Frozen 16 KiB worst-case budget for every 4 KiB range
The exact optimizer enumerates each tile's real compressed alternatives and solves a shortest path across logical seams. One or two frames can cover a 4 KiB request, so exact neighboring-frame costs are sufficient. Compare against the **best feasible fixed** layout, not just the larger but often infeasible fixed 64 KiB. [Protocol](FROZEN.md) · [native matrix](raw/metrics.tsv).

| Input | Best feasible fixed → exact charged archive | p95 selected stored bytes, fixed → exact | Actual verified in-memory decode diagnostic |
|---|---:|---:|---:|
| Compiler ELF, holdout | 169,643 → 169,643 (0%) | 15,302 → 15,302 | Same layout |
| Unicode tables, holdout | 41,072 → 39,621 (−3.53%) | 10,925 → 11,221 | +32.8% paired wall |
| Raw Parquet, holdout | 93,672 → 92,370 (−1.39%) | 8,245 → 15,076 | +85.4% paired wall |
| Timezone zip, previously used cross-check | 103,294 → 91,982 (−10.95%) | 9,634 → 11,670 | +32.7% paired wall |

Only one of three new families beat its feasible fixed layout by the required 3%. The synthetic mixed-entropy control saved 3.97%; it does not rescue the rule. The conservative mixed policy was less aggressive and sometimes safer against overhead, but only removed 1.71% from Unicode, zero from new ELF/Parquet and 7.43% from the reused timezone input. For raw Parquet the exact policy increases p95 decoded bytes from 8 KiB to 32 KiB even though its tuned small-request worst case still fits.

## Mechanism checks
- Identical fully validated frames, explicit SHA on stored bodies, exact plaintext on sample reads; all valid one-byte-before-frame starts plus 128 deterministic samples per layout. Exhaustively checked approximately 11.09 million **modeled** valid 4 KiB positions over 36 object/layout lanes. Compared the DP against a brute-force optimizer on each short tile prefix. The primary test and separate diagnostic both pass. No weakening of engine integrity or new wire format.
- A post-result [budget sensitivity and decode experiment](FOLLOWUP.md) verifies the tradeoff. At 9 KiB Unicode saved 8.81%, but at 12, 24 and 32 KiB it ties the best fixed baseline; compiler ELF is within 2.47% at every other budget. The CPU-only timing uses actual decode and SHA on 192 matched exact ranges per side, five alternating pairs. The first timezone pair was noisy, but all five slowed down. No physical network or local disk time inferred.
- Trying all sizes spent 0.13–0.47 s per object in this local run (one options-building observation each), including multiple compressions over the same logical bytes. A production selector would need to avoid most candidate encodes or reliably target a workload that repays them.

## Handoff
Keep the fixed geometry incumbent. The useful artifact is the exact charged comparison and proof that a fetched-byte cap alone can buy modest density at a much larger decoding-time cost. If a real workload can tolerate extra decode, first freeze a second decoded-byte or latency budget and a cheap predictor, then compare against DF23's actual authenticated local/signed paths. Do not describe the reference result as storage savings on ZeroS3 production packs.

[Code](code/) · [Raw tests and receipts](raw/). Run `bash code/run.sh REPO /path/to/go FRESH_SCRATCH`, then `bash code/followup.sh /path/to/go SAME_SCRATCH`.
