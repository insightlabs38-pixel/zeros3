# MA74: bit-exact GGML quantization microarchitecture

Closed DF39 a87a40f2, contiguous 105114–106990: qcore importance matrix,
weighted/unweighted row quantizers and IEEE float helpers. Ends before the
sibling model container's delta constants at 106991. Report archived wire
bytes unchanged for selected microarchitecture patches; do not trade quality
or production compatibility for speed.

1. Importance matrix: inspect parse/caller contract, preallocation by entry
   encoding bounds and hot vector loop. Compare owning per-row buffers versus
   any staged or arena design fairly on small, mixed, huge lists and duplicate
   names. Preserve raw bits, stored ordering semantics, invalid values/refusal,
   optional trailer and independent ncall normalization (no reciprocal
   substitution without exact qualification).
2. IQ3_S startup: exact integer-neighbor distance ranking and fixed tie order.
   Compare large sort against a bounded top-distinct-level histogram; cold
   initialization, allocated bytes, grid/lookup exactness and recent audio/model
   styles. Keep concurrency and observable scratch semantics.
3. Hot paths: quantify static IQ4 threshold lookup, half subnormal conversion,
   row geometry and numeric special cases. Require exhaustive binary16 decode
   and midpoint qualification; exercise weighted strict/FMA and independent
   upstream legacy bytes in native model lifecycle. Arithmetic sequencing,
   tie rounding/NaN/Inf and stale per-row IQ3 codes cannot be relaxed.
4. Persist ablations, genuine negatives and an integrated tested patch if a
   hypothesis is materially useful. Next MA75 starts at 106991.
