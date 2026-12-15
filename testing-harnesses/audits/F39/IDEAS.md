# F39 ideas (out of scope here)

- LZ4 page restart checkpoints. A LZ4_RAW page replays its whole block (about 9 ms per 4 KiB read on d-pq-lz4).
  An exact restart needs the encoder's hash table at the checkpoint (16 KiB for the fast encoder), the anchor and
  the output offset, because the table depends on every earlier insertion. Worth it only for read-hot pages; needs
  a compact authenticated table encoding. Modelled, not built.
- Explicit Brotli command programs for read-hot pages. Every measured Brotli page is one meta-block, so a range
  re-encodes the page (95-100 ms). Storing the command stream and prefix codes would make ranges cheap but costs
  recipe bytes near the compressed size; it belongs with a read-price model that can choose it per page.
- Window cache default. The opt-in decoded-window cache turns repeated nested and Brotli ranges into 59-170 us
  reads, but made serial 64 KiB nested reads slower (8.5 to 12 ms p50 on d-mvn strong). A default needs a policy
  that caches only replay-expensive windows.
- Zstd nested seek index. The candidate records gzip seek indexes for nested containers; zstd keeps depth 1. The
  same change applies once a nested zstd family exists to measure it.
- Existing stores keep CDC or whole reconstruction for nested gzip until maintenance rebuilds the representation.
