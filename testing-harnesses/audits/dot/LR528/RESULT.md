# LR528: preserve pipeline overlap without charging every short run for new metadata

[ParaSync, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf)
separates CDC boundaries, checksums, matching and reconstruction to
overlap their costs. Its repair stream applies patches by absolute
offset; ZeroS3's authenticated HTTP stream still emits bytes in
order. The transferable question is which stage pays the fine-grained
work cost when offsets are already known, not whether to emit out
of order or use weaker chunk proofs.

[HATS, FAST 2026](https://www.usenix.org/conference/fast26/presentation/ren)
treats maintenance and foreground scheduling together so benefits
are not confused with load shifted to other tasks. ZeroS3 already
caps large-stream admission, tasks, and in-flight logical bytes.
Do not change those caps or widen scope to maintenance scheduling
based on a single active-stream experiment.

MA1592 forced smaller runs first, and MA1594 checked the real effect
at the stock cap by composing public archive chunks across earlier
warm packs. In the second test, per-response task metadata reuse
removed about 12% of counted allocations; contiguous runs had little
to reuse. The next proof is normal cancellation/closure and preserved
serial fallback, not more worker width. MA1593 separately measures
repeat dictionary resolution; compare with the earlier verified
allocation patch before attributing a gain to caching more state.
