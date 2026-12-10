# MA1056: qualified exact IQ4 interval lookup

Clean patch on integrated DF65/66 097a411, preserves exact float32 boundary decisions and the native serialized quantized format. No change to weighted sums, blocked sizing, FMA selection, or storage policy.

- Stock/new outputs matched on bit-expanded real F16 rows from all four pinned Pythia checkpoints in both IQ4 layouts, with/without importance weights and both arithmetic modes. Direct float-pattern controls passed.
- Focused native quantized derivation/importance matrix and nonportable fallback suite passed, plus scoped race checks and Linux amd64/arm64 builds. MA1054 speed is isolated row work, not a full native model-container promise.
- Whole-index codebook only bypasses the legacy search when the finite interval supplies either a single result or two adjacent candidates. Ambiguous intervals fall back to the existing search; ties keep the same float32 subtraction expressions.
