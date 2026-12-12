# LR722: range-decoder code generation before assembly or format changes

## Primary sources
- [XZ v5.8.5 range decoder](https://github.com/tukaani-project/xz/blob/v5.8.5/src/liblzma/rangecoder/range_decoder.h): read variant-selection notes, decoder state macros, and probability-selection implementation. The maintainers describe architecture- and compiler-dependent tradeoffs between ordinary C, branchless C and x86-64 assembly.
- [Lasse Collin's Linux XZ patch, November 2026](https://lists.openwall.net/linux-kernel/2026/11/13/2210): read the rationale, module decode comparisons and local range/dictionary state changes. That is a full-module decode result on the stated CPU/compiler mix, not a ZeroS3 partial-read result.
- [Go compiler bounds-check issue #77375](https://github.com/golang/go/issues/77375): read the report and expected optimization. It is evidence that an inlined context can affect bounds proofs, not evidence that this particular decoder is affected.

## ZeroS3 implications
DF76 already brings decoder state into local variables and current rcSel uses conditional moves on amd64. Do not count state-localization again, port C inline assembly as a default, or infer an ARM result from an amd64 measurement. MA2350's two mask-selection substitutions were byte-exact in 28,800 signed reads but increased CPU 5–33% on the tested lanes; no patch selected. MA2352 isolates tree shape/bounds from bit selection: fixed-width 3-, 6-, 8-level tree access, unchanged normalization and probability update, direct updated-state proof and signed warm range/whole trials. Run independent small direct tests and inspect CPU/allocations by lane before deciding which (if any) to qualify. Neither literature nor native measurements here justify a wire/storage change.
