# Patch manifest

Base: preferred MA140 source SHA-256 `b6ece14806f4285509554761d3cff3afc4bf99eea1cd47c735f3fc01c7440d9e`. All screened alternatives apply individually to that base, never on top of another alternative.

- `patches/selected.patch` exactly equals `safe-screen.patch` (SHA-256 `1f6977b762bd52f42ccc3e58f4f5b739f7208d8ea6c2b342217f32fc3534dec6`), producing `37215057f621d7331aff03b48d7a0ec342e46033e7670db0d2575c671f8dd4a2`. Verified via git apply --check and byte-for-byte rebuild against the native source.
- `views-screen`, `filter-screen` and `split-screen` separate the individual mechanisms. The filtered and all-initial screen uses 75% borrowing rather than the selected full-only approach. These are valid controls, not cumulative changes.

Touches only planPackBatches and carryLivePacksOnce grouping, plus a pure cold-partition helper. No changes to serialization, filesystem or verification.
