# MA2055: residual program assembly, independently
Baseline `4074ce8cc838b1dfee37962979978d1adcefa1ea`, Go 1.27 linux/amd64.
Uses MA2051's release matrix, LR651 helpers and LR631 archives. Bit 1 emits residual
differences into a shared buffer. Bit 2 sizes the literal scratch and final assembled
program. All 108 envelope and ordered-layout configurations matched.

The shared arena alone had effectively no median allocation effect.
The size-only bit allocated 7.3% less on the frame-only and planner lanes,
and 2.2% less on demote-off. Its median wall ratios were 1.017, 0.997, and 0.976.
Do not add shared-buffer ownership complexity for this measured return.
