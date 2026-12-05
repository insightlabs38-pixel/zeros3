# LR46: amortize exact entropy tables across small independent model windows

Do not repeat DF7's numeric residual, XOR-vs-arithmetic, or detached basis
studies. Native ZN7 already orders integer residuals and codes them conditioned
by reference exponent (NRC). The new question is whether nearby independent
model windows can share a codebook or its setup time without sacrificing exact
range reads or increasing lineage and metadata cost.

1. Compare full primary texts: ULPack, NeuralZip, ZipLLM, TensorDex, direct
   model weight entropy, and late-2026 read-on-demand/tiered compression.
   Distinguish model checkpoint storage, KV/runtime compression, inference-only
   quantization, stored space, and selective decode setup time.
2. Use this engine's current native residual and codebook model as control.
   Sample authentic public checkpoints with pinned source revisions and exact
   tensor byte ranges; avoid DF7's held-out cohorts for any training feedback.
   Freeze small window sizes and train/validation split. Include independent
   temporal holdouts, reference-misaligned, and high-entropy negative controls.
3. Separately model or directly encode shared reusable distributions and
   derived-frequency decode setup. Charge bank bytes, selectors, residuals,
   independent frame digests and optional reference reads. Include local
   native fallback and simple DEFLATE/bitplane control. A prototype should
   read independently authenticated windows, not change production layout.
4. Compare packed/window-local byte and timing receipts, cohorts with no
   gain, and decoder restart plus error behavior. Record assumptions for
   a format proposal and do not adopt one solely from abstract ratio claims.
