# MA76: numeric model planning work and admission

Audit closed DF39 lines 108195–109393 (dtype, sample ranking, structured and
quantized candidate selection, windows and streaming numeric writer). Read
estimator, source adapter and coding callees in place. Next contiguous
block begins 109394. No changed on-disk layouts.

- Preserve exact native proxy scores and byte-for-byte selected output while
  separating residual/exponent materialization and ReaderAt sample overhead.
  Exercise legal low sample settings, mixed dtype and row permutations.
- Quantized planning, not producer arithmetic: measure repeated exact
  widening/rounding across profiles, expanding prefix scoring, and profile
  ordering ties. Use pinned real bases and negative exact producer lanes.
- Examine exact-oracle grouping and streaming target work; retain bounded
  changes only if picks, work counters and output match in mixed geometries.
- Keep measured alternatives and negative results independently reusable.
