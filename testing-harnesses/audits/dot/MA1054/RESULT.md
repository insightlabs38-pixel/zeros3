# MA1054: bit-exact IQ4 quantizer lookup

Advance the exact constant-codebook lookup alone to native qualification (MA1056), not the combined stack.

- Integer buckets record legacy levels at both ends; in the one-threshold case compare the original float32 subtraction expressions, preserving exact ties, NaNs and infinities. No approximation or changed quantizer mode. Over five million direct comparisons plus 160 complete byte-identical row checks exercised both IQ4_NL/IQ4_XS, strict/FMA, optional weights and near-zero groups.
- Normal 256-value block, local row median ~0.56–0.58×. Truncated-mantissa shapes ~0.64–0.71×; sparse weighted 256-value shape showed no benefit. No allocation impact and no whole-ZN7 speed claim.
- No consistent benefit from the independent unweighted moment bypass or rounded multiply reuse alone. Do not carry them into the clean candidate without new evidence.
