# MA77: exact numeric fitting and model entropy encoding

**Verdict: EFFECTIVE for exact encoder and fit work; sparse gate remains research-only.**

**Baseline:** closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`,
`zeros3.go` lines 109394–111105. All accepted changes are patch files only.
They preserve archive bytes; none adds a format or production dependency. All 406 exact output
lines agree, including nine native structured archives. Seven scoped race
tests and eleven ordinary native tests cover the selected patch.

| Mechanism | Evidence |
|---|---|
| Reuse rank deltas and dead SVD workspace | Share one float32 difference matrix across trial ranks, with the same random seed, floating operation order and final rounding. Reuse the dead projection allocation for later transpose products. On 192×256 BF16 structured-rank fitting, 3.57 → 2.57 MB/op before adding the rank-size bound; F32 4.94 → 3.95 MB/op. |
| Reject only impossible rank and precision trials | A rank’s coefficient bytes alone cannot win once they meet the existing strict proxy threshold. This preserves the winning fit and adds no format change. BF16 rank panel: 20.7 → 12.7 ms and 3.57 → 2.00 MB/op, including the shared workspace changes. The first 64 exact narrowing checks are also done before allocating large F32 output: first-word/word-63 failures fell from 65,536 B/op to zero; accepted or late-failure cases still pay the native allocation. |
| Fuse affine candidate scoring | Load and key each sample once; preserve candidate summation and earliest tie. The standalone BF16 dense lane was about 2.14 → 1.75 ms. Direct much smaller score fixtures include nonfinite values, bit-distinct signed zero, duplicate candidates and differing strides. |
| Count each NRC length once and skip decode tables on encode | Native one- and four-context entropy estimates retain symbol order. Encode-only rANS books avoid allocating decode slot maps. The final late-codec lane also skips the context scratch and memoizes repeated, bit-identical log probabilities. SmolLM2 BF16 4 KiB: 56.7 → 26.8 µs and 23,848 → 5,928 B/op; 64 KiB: 697.6 → 408.6 µs and 128,505 → 79,864 B/op. |
| Direct first-sight float packing | Byte-aligned BF16/F32 lanes put raw sign/mantissa bytes in their existing positions and re-read exponents instead of storing a symbol slice; F16 keeps bit packing. SmolLM2 BF16 64 KiB: about 371 → 282 µs and 227 → 178 KB/op. Pythia F16 allocation wins were clear; large-window time was near parity. |
| Prefix repair stream without recopy | Count bytes occupy a short reservation, removed before the existing DEFLATE decision. Dense patches: about 74 KB less allocator traffic and three fewer allocations; wall time was mixed. Sparse, no-patch and compressed outputs still match exact native bytes. |

## Promising but not a production gate

The sparse prototype takes precisely the current 48×48 and 512 points and
asks the native probes to read a compact image of the same values in the
same order. It matches both decisions in 45 synthetic dimensions/styles/page
cells and six authentic pair/page cells. A 512×2048 mixed-width noise case
read 0.95 MB instead of 6.29 MB with tiny blocks, but asks for 2,464 reads.
The two genuine 256 KiB source slices remain exact negatives and see no
saving at larger granularity. Authenticated compressed base windows may
amplify I/O, rather than benefit from this small logical view. Keep only
as a research prototype, not native default.

The column-transposed orthogonalization and manually unrolled multiply
are preserved as alternatives. Transposition costs more memory and the
isolated timing results are mixed; neither is in the selected patch.

[Reproduction](REPRO.md) · [Next](NEXT.md) ·
[Codec A/B](raw/codec-paired-medians.tsv) · [Bounds A/B](raw/limits-medians.tsv) ·
[Exact fingerprints](raw/equality-final.txt)
