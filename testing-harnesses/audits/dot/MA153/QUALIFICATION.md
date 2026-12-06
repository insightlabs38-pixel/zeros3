# Qualification

- Old representation, exact hex alternatives and binary projections agreed
  on minimum tier, requested-tier mask, uniform hit/miss and versioned
  native root observations. Microbench covered 75 distinct cells with
  four repetitions each; live metadata tests retained shared input strings.
- The word-parallel/table encoders produced exact original lowercase hex
  for all input byte values at every offset and seeded wide digests.
- Report hashes matched byte-for-byte over the same frozen sealed stores,
  120 matched whole-plan cells. Both original and table variants read
  exactly the same native pack files. Earlier separately generated
  fixtures were not hash-comparable and did not inform selection.
- The independent nonselected table source passed five ordinary native
  tests (real root observation, tier moves/rewrites and classification).
  No global default, race/standalone qualification claim, or storage win.
