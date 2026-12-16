# F42 ideas beyond scope

- Philox key/counter inversion for lane 2: with a known key, one 16-byte block gives the counter, making the
  catalog offset search O(1) instead of generating the whole window. Only helps provenance-hinted Philox.
- SIMD (AVX-512) Philox4x32/4x64 to reach SHA-256 parity; portable Go is 227/647 MB/s.
- Persisted MT19937 checkpoints as an optional rep index (about 1% of the stream) so ranges cost at most one
  checkpoint interval; the prototype regenerates from the seed.
- Direct create without chunk writes: the generate op could publish the rep record without first writing CDC
  chunks, removing PUT cost and the temporary 67 MB allocation for large objects.
- Per-range integrity for generated sources: a small Merkle digest over fixed generated blocks would give ranges the
  same proof CDC chunks have, at about 32 B per block.
