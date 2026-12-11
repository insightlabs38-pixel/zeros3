# MA1268: retain the short-scan win without blindly warming every pool

MA1266 reproduced a native shape-changing case where live buffers
shrank but idle heap and allocation increased. Compare stock,
three-class clipping, only-short clipping (<=512 KiB), and preferentially
reusing an existing full buffer before allocating a smaller slab.
Keep original active charges and exact scans. Use the same real pack
fixture and child origin, with shape-changing and short-only passes
under normal GC. Measure true live lease/cap, post-idle heap,
cumulative allocation, origin counters and time separately. No default.
