# LR68: exact smaller native reference indexes

**EFFECTIVE for retained prefix-index memory and native-order lookup.** The CLR-only guarded word layout uses compact sorted 32-bit words, exact class ordinals and an inverse for encode. No stored format, prefix byte, DEX representation or general class-index contract changes. [Primary research](PAPERS.md) · [Method](METHOD.md) · [Reproduce](REPRODUCE.md) · [Code](code/).

| Lane, six native traces | Retained index arrays | Median traced lookup versus stock |
|---|---:|---:|
| Stock | 29.70 MB | 1.00× |
| Fixed four-byte + exact spill | 7.53 MB | Lower footprint; not consistently faster |
| Ragged exact minimal prefixes | 9.70 MB | Potentially useful where long prefixes are common |
| Adaptive nibble routing | 7.89 MB | Mixed; 0.73–1.32× |
| Rank-ordered four-byte + word compare | 10.73 MB | 0.43–0.85×, faster in all six |
| Scoped CLR engine patch | 10.67 MB across the captured sets | Eligibility checked per immutable directory |

- **Native coverage.** Six official DLL restores verified exact output. 668,261 observed encoder prefix calls, 121 directories and 799,541 classes; no cap drops. 2,361 small-directory calls below the trace threshold were excluded and not extrapolated. Across the larger geometry screen, 336 directories/1,076,051 classes from 24 authentic releases required at most four prefix bytes. Fixed4 was smallest on that real workload (40.06→10.29 MB).
- **Retained footprint, not peak.** Dedicated process started from the same source captures and kept only one representation after forced Go GC. Rank-word median steady RSS 40,700→22,160 KiB; median live HeapAlloc delta 30.29→11.00 MB. Extra copies/ordinals made capture-load/build allocation 150.88→161.89 MB. Peak RSS did not show a reliable comparable gain; this is not a server RSS result.
- **Failure geometry matters.** At 1,048,576 uniform synthetic IDs, stock 707 ns and rank-word 324 ns median on the local replay. A 262,144-entry, deliberately shared nine-byte prefix lane made the unchecked rank-word prototype 5.82× slower. The CLR patch leaves that lane unchanged: require 512+ classes, all finalized widths 1–4, and normal k0. Wider or ambiguous full identities never discard original bytes.
- **Exact semantics.** Packed words are read only after the same full-width sort and prefix length calculation. The fast probe checks the exact bytes consumed; fallback distinguishes missing versus truncated reference bytes. Put uses the inverse to emit the same byte sequence, and the result carries the same untouched suffix. The gated implementation replayed all ordered calls. Array counts, duplicate and native receipts are preserved.

- **Whole-codec gate.** Both Roslyn and Json.NET used 3.6–4.9% more total allocated bytes on actual encode/decode, despite the smaller live directory. Process CPU varied too widely, including the same-base runs, to establish an overall CPU or pressure win. The time ratios in the narrow lookup experiment are not application throughput. Preserve the qualified patch for scoped use; do not replace the cumulative preferred engine in this batch.
- **Engine exactness.** Actual guarded implementation reproduced the ordered replay and 228 native cells (174 usual, 54 additional official holdouts). The integrated gate covered 196 shape/width combinations. Ten scoped root tests, vet, standalone build and 24 scoped race native receipts passed. No full root, service-load or disk storage claim.
- **Next.** MA117 resumes at repCLCtx.Put/Get (DF42 line 138553), starting from MA116 preferred. Use the separate LR68 word patch as a measured alternative, not the baseline. Consider keeping one class-order word instead of an inverse rank, or fusing word construction with prior allocation. Accept only an independently measured whole allocation/throughput win.
