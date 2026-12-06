# LR102 next: multipart fallback streaming without changing chunk boundaries

Read current primary CDC research on stream/partition boundaries and chunk
locality. On ordinary completion that must recanonicalize, compare per-chunk
read, request-local verified pack handle reuse, and bounded coalesced reader
returns. Verify complete object bytes, SHA, multipart ETag, chunk boundary
sequence and failure behavior. Keep the established proof path and digest
validation independent; do not change the storage format or add a codec.
