# LR92 candidate: recover useful high-entropy cold compression without a broad slow path

MA152's actual native recoder found two counterexamples to fixed prefix
histogram screening (uniform histogram/strong repetition; compressible
tail behind a noisy prefix), but its 62 heldout windows did not warrant a
policy change. Explore whether compact statistics that see correlation or
independent windows can improve cold compression on genuinely distinct
real families, not simply rescue the easy synthetic witnesses.

Read primary work on fast compressibility prediction, match/repetition
sampling and 2025–2026 practical codec screening. Separate raw-prefix
classification from the encoder's own per-block histogram gate, compressed
fallbacks and final stored bytes. Freeze dev/heldout across multiple byte
families (binary/structured as well as log/text and already compressed),
with reproducible public sources, strict caps and matched time/CPU/bytes.
Measure full codec work and exact restoration; reject a new default unless
gains survive heldout and entropy/CPU controls. Keep research code and
negative thresholds separate from the preferred audit source.
