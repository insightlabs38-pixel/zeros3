# MA2878 — Bound pack-ID string ownership while opening locator runs

Every descriptor currently hex-encodes the same 32-byte identity into
an independent 64-byte string. Price a small stack scratch that emits
8/32/128 IDs per immutable string slab, then slices them without copying.
Compare the already-optimized borrowed decoder so scratch savings are
not misattributed. Validate every parsed descriptor and ID exactly.

Charge CPU, allocated bytes, allocation counts, and worst sparse owner
retention (one surviving ID per slab after a run is dropped). Bounded
sharing must not be described as a heap saving merely because allocation
counts decrease. No changes to files, IDs, or runtime authority.
