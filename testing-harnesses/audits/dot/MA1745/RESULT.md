# MA1745: one DF79 patch for remote read-index setup, decode, and eviction

DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`; engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Apply `df79-qualified-remote-read-index-complete.patch` with `patch --fuzz=0 -p1`. The patch changes the engine and two existing test files; the latter preserve their original assertions and adapt test setup to the cache layout. It supersedes stacking MA1736 and MA1737 when targeting DF79.

- Build raw-only indexes in one bounded verified pass; mixed-codec packs keep the known general builder.
- Keep compact binary read-index offsets and account for their retained bytes alongside the encoded index. Replace the slice-scanned LRU with list/map eviction while preserving the same budget and order.
- Existing raw index images checked byte-for-byte against the old generator; covered parses preserved each entry and lookup, cached-byte accounting and eviction order. Healthy authenticated remote LZRC range reads, producer identity, five focused/four race checks, and Linux amd64/arm64 builds qualified the combined implementation.

Prior measurements were independent (MA1732, MA1735, LR572); do not add isolated savings or infer whole-handler latency. This patch neither persists local raw proofs nor changes any storage or wire format.
