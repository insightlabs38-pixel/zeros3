# DF88 ideas (future work only)

- **Batched authority imports.** With the read-only prefix pipelined, recursive authority replication
  spends about one serial round trip per object, on the import. One import carrying many closures would
  remove most of it, but needs new endpoints, capability negotiation and per-object partial failure
  inside one request, with publication order kept.
- **ETag without a second pass.** An identical rerun's commit CPU is 36% MD5 and 34% SHA-256. Reusing
  an earlier version's ETag for bytes whose fresh SHA-256 matches it would remove most of the MD5, but it
  accepts an old object hash, which DF88's brief forbids. A destination-side policy could revisit it.
- **Pooled loose-chunk reads in commits.** os.ReadFile allocates per loose chunk; GC and allocation are
  about 7-10% of commit CPU. Reading into per-request buffers, as the deep chunk check now does, would
  recover part of that.
- **Physically sorted remote issue, dependency-ordered bodies.** Not attempted. Whole-pass windows keep
  the plan's order, so sorted issue per window (DF87 IDEAS) can be added without changing proof timing.
- **Body cost estimates from use.** The body-proof gate charges cache caps clipped to body size; measured
  use per body (frames and windows actually held) would admit more bodies on stores of large deltas.
- **Lookahead from RTT.** authReplLookahead is a fixed 4; at 50 ms and above, 8 still gains. Sizing it
  from measured round-trip time and spool bytes would keep disk use bounded and latency hidden.
