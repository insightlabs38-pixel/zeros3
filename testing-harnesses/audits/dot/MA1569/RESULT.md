# MA1569: model copy is not the decoder bottleneck on these blocks

Seven valid source, presets and binary holdouts reproduce exact
output with literal-context tracing. Real source variants touch
4 of 8 or 6 of 8 contexts; ELF touches all eight. Unused
contexts alone are not a reason for lazy initialization.

The full 14,660-byte warm adaptive model assignment is about
204–258 ns with zero heap allocation. Copy plus decode under
the same fixture/code toolchain is 0.324–1.685 ms. Even deleting
the entire measured copy would remove under 0.08% of time
in these warm controls. A lazy per-literal check would need a
different, measured bottleneck to pay. No engine change.
