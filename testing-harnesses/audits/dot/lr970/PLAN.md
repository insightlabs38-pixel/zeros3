# LR970: priced reference-exponent coding in checkpoint trajectories

The October 2026 [ULPack paper, §§3–5 and appendices](https://arxiv.org/html/2610.14184v1)
uses an exact ordered-IEEE modular difference and separates bit length, two leading bits and
raw tails. It reports training-trajectory structure, not authenticated offset-read costs.
The December 2026 [Decompresso study, §§3–4](https://arxiv.org/html/2612.18027v1)
instead organizes independent segments around known consumers; its GPU seek and throughput
assumptions do not carry over to arbitrary S3 Range access.
[Brevis, §§2.1–2.3](https://arxiv.org/html/2608.02162v1) prices the complete reversible
representation under a bounded search rather than settling by entropy; use that standard
when comparing format variants in this engine.

Use named, pinned 256 KiB Safetensors ranges at the same element offset across three genuine
SmolLM2-135M/Pythia-70M/OLMo-2-1B steps, per embedding/attention/MLP. No model code execution,
no full checkpoints. Compare aligned short/wide gaps and a disassociated reference
with the same marginal histogram, 4/16/64 KiB independent range frames, same-zlib byte-plane XOR/
ordered-ULP, and exact token plus raw-tail ablations with no exponent grouping or shifts 0/2/4.
Include each table stream's actual bytes and 36 bytes of modeled per-frame digest/location;
price reference-frame reads separately from durable delta size. Exact byte replay covers signed
zeros, exceptional bit patterns, subnormals and all public frames. This is a practical zlib
screen, not ULPack's rANS implementation, not a native S3 result, and not a new format proposal.
Promote only if a measured held-out family benefits after model bytes with a competitive
no-reference guard and a realizable cold range budget. Otherwise preserve the negative result.
