# Primary literature, checked full text

- [Oxbow, OSDI 2026](https://www.usenix.org/system/files/osdi26-kim-jongyul.pdf),
  §§4.4–4.5 and Fig. 7: separates the dependencies of foreground fsync
  from background commits, including staging and device completion.
  ZeroS3's queue-drain wait occurs after its own persistent group and
  in-memory apply; no CSD, DMA or journal semantics need to be imported.
- [HATS, FAST 2026](https://www.usenix.org/system/files/fast26-ren.pdf),
  §§4.2–4.4 and 6.2: coarse scheduling helps throughput without
  necessarily helping p99, and finer co-scheduling has distinct effects.
  Transfer the use of orthogonal ablations and class tails, not its
  replica selection or compaction scheduler.
- [F2FSJ, OSDI 2025](https://www.usenix.org/system/files/osdi25-cui.pdf),
  §§3.2–3.4 and Fig. 5: epochs separate the control plane from logging
  progress, while data is flushed before committing metadata. Consider
  separating notification from dispatch, not per-inode or epoch format
  changes; the current ZeroS3 group order is already authoritative.
- [SpecLog / Belfast, OSDI 2025](https://www.usenix.org/system/files/osdi25-bhat.pdf),
  §§3–5: downstream processing can begin on explicitly speculative
  delivery with later confirmation/failure. That interface is not valid
  for an ordinary S3 success response. This experiment only observes
  a point *after* the existing sync and namespace apply both return.

These are design inferences, not claims that the cited systems share
ZeroS3's acknowledgment contract, hardware configuration, or speedups.
