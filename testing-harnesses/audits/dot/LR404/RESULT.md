# LR404: retain incumbent exponent shift

On the same four immutable Pythia-14M checkpoints, 1,320 restart-window comparisons decoded with exact target bytes. Kept the original reference-exponent shift in the symbol, explicitly included zero-prefix controls, and charged all per-window headers. No version change.

- Zero-prefix shifted controls are within 0.03% of incumbent late aggregate, confirming the original comparison lost a real production capability. One-leading-bit shaped variants recover a modest **0.21–0.51%** late; per-window best-size oracle reaches only **0.23–0.53%**. Fixed and best-size results are both too small to justify a new coder here.
- Early, unshifted 16-context two-bit mode remains best as in LR403; charged gains **1.66–2.40%**; wider oracle **1.79–2.48%**. The shifted mode alone only saves about 1% at wider early windows. Do not conflate local trajectory opportunity with all stored tensors.
- This tests one model family and no external book. Keep the existing codec and pursue same-wire runtime work. Full normalized stream and reference data pins are reproducible; no model weights committed.
