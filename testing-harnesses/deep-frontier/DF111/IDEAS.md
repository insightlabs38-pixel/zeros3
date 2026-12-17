# DF111 ideas (future)

- **Derived stream base.** A managed stream's first version costs 12–22% more than the raw file once compressed
  (identity prefixes are high-entropy), which is most of what held-out DEX gives back with 3 versions per key and why
  CLR never wins. A stream node could instead be derived from its own original (store the raw file; produce the stream
  by the deterministic encoder on read, proof at publication): bases at raw cost, deltas at stream cost. Needs a
  forward-transform representation class and an encode-per-read price (DEX encode 60–70 ns/B).
- **Managed decoded-object reuse.** Nearby reads of one managed object decode the whole file each time (near class
  50–400 ms per 4 KiB read); a bounded cache keyed by the record could serve them, if an archive workload shows
  repeated reads of one object.
