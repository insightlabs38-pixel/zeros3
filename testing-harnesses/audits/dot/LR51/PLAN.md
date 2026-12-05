# LR51: Reversible model layouts and native packed-byte accounting

Active. Explicitly closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b, with LR50→MA84→MA85 isolated patch composition available as the tuned control. Start at model plane transforms, representation residuals and native final pack pricing, not approximate quantization.

1. Cover publisher full text for recent LLM weight lossless formats, GPU-oriented exponent coding and general CPU floating-point compression; explicitly separate runtime architecture, ECC/bit correctness, dictionary or format overhead, and actual whole-file bytes.
2. Use frozen published model artifact slices from Olmicro, OLMo-2 RLVR and additional held-out BF16/FP/quantized data where available. Compare native byte planes, field-aware exponent permutations, blocked variants and generic exact bit grouping. Include absolute bytes and cross-version XOR, disjoint held-out roles, and non-floating controls. Include padding/headers/basis dependencies and admit no loss of dtype bits or native verification.
3. Measure real native compressor output, pack physical allocation after finalization, exact restored bytes, 4/64 KiB ranges and reads/CPU tradeoffs where possible. A mechanism that requires a new archive mode remains a separately priced research prototype unless it meets those gates. A transparent original-wire transform optimization may qualify separately.
4. MA86 resumes at DF40 123106 if no new explicitly closed head has been reconciled.
