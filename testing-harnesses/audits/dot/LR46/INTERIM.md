# LR46 first exact repeated-codebook measurements

Nine full primary texts read, with the November ULPack revision and late
November exact runtime/weight work inside the panel. Native NRC already
conditions ordered residual lengths on reference exponents; this test reuses
model distributions across independent real frames, not the same idea under
a new name. Three FP16 Pythia-14M checkpoints and two BF16 SmolLM2 model
versions are pinned; fitting rows and withheld rows are separate.

At 4 KiB, the sparse table bank with unsupported-symbol fallback beats an
exhaustive current-coder baseline by 9,933 B on the BF16 base-to-instruct
cohort after charging the entire group bank (about 1.31% of compressed bytes).
FP16 near-step saves about 1,286 B, but distant and negative controls have
little or no value. At 16 and 64 KiB this does not yield a broad storage win.
Every compressed stream was checked through both the stock-style native
table decoder and the prepared-table syntax. No new production format
or model weights are published. Next measure table reuse CPU and actual
first-bit residual refinements before drawing a deployment conclusion.
