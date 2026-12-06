# LR99 next: Validate ordered front-coded bytes without copying the full key

Review current compressed-order research alongside production block iterators.
Compare the copied-key control with exact pre-overwrite suffix comparison and
optionally inherited separator offsets. Use unmodified V4 writer artifacts,
long shared prefixes and short/opaque controls, page and whole-proof timing,
matching counts, and ordinary reopen. No changes to V4 bytes or strict order.
