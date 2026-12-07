# MA455: return the reverse reader by value
**Allocation winner; store-path qualification pending.** A two-field local reader was allocated once per Huffman stream. Returning the small value rather than a pointer also applies to FSE sequence and weight decoding. Three callers retain identical read/skip semantics. No pooling, new branch per symbol, format or storage change.

- Isolated literal decode went from 48–212 allocations (1,536–6,784 bytes) to zero across all 8 native fixtures.
- Full frame parse saved 84–383 allocations and about 2.7–12.3 KiB allocated per fixture. Allocation savings are deterministic; wall time was mixed and noisy.
- Same plaintext, rebuilt input stream, mismatch/error comparisons, one/four-stream coverage and AB/BA method as MA455/README.md.
- Parent source SHA-256 `5c28820eead7f5248225849c8c23af1a99b3262227c8e6d57614d5a0252d08ac`, adjusted source `664de22789df06fefbebcf2bb0eaa4129bbc98666e44ddf3ad4a7a7dd4ce551a`. Apply the value patch directly to that parent; do not include buffered lookahead.
