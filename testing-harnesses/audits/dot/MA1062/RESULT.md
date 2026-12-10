# MA1062: exact FPE raw byte lanes

Tested original-wire exact payloads and decode across 67 inputs, FP16/BF16/FP32, partial groups, sparse/full exponent shapes and real F16 checkpoint samples. Independent width-specialized raw packing, omit exponent vector, and direct byte-aligned undo. Advance byte-aligned widths independently if clean scope qualifies.

- FP32 65,536-word direct packing ~0.62× first control versus A/A 0.75×, decode ~0.56× vs A/A 0.71×. BF16 4,096-word encode/decode ~0.71× first control, decode A/A effectively flat. Timings were noisier at larger BF16, no general throughput claim.
- Avoiding the exponent list saves 65,536 B on wide windows; time mixed, including small F16 slowdown. Generic F16 packing/undo held from clean candidate where results did not reliably separate. All retained bytes little-endian and bit-for-bit unchanged.
