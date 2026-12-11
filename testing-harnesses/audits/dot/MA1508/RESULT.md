# MA1508: zero-allocation lazy prefetch trades against hot mandatory reads

Production-code candidate, compared in two separately compiled binaries with three alternating brackets. Fully warmed prefetch enqueue-plus-drain fell from 416→54 ns for one range and 12.1→1.48 µs for 32 ranges; allocation fell from 120/3,841 bytes to zero. The demand loop uses a warmed native page cache and calls the existing mandatory read API.

The hot 4 KiB demand control moved in the wrong direction: 177→202 ns medians, slower in all three paired ratios (1.04×, 1.17×, 1.07×). 64/128 KiB controls were mixed. Demand allocations did not change. The prototype generalized the demand acquire loop to serve the lazy prefetch view, so this is not a drop-in warm-only gain. Do not select the combined refactor in this form. Follow up with the small worker-refund change alone, which keeps the mandatory require path byte-identical, or a separate no-allocation view only if the extra implementation is justified.

The probe patch has the immutable test-build source seal applied and is published for future comparison, not recommended for integration. All tests and benchmarks here use valid cached payloads.
