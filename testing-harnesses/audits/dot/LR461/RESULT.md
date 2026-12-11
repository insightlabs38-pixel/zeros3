# LR461: look for maintenance reuse without sharing stale liveness

- [DINGO, OSDI 2026, sections 4.1 and 4.4](https://www.usenix.org/system/files/osdi26-athlur.pdf)
  co-times independently flexible reads of immutable sealed blocks.
  Callers retain their original read semantics and account for blocks
  that may disappear before use. For ZeroS3 the bounded first test is
  one common reachability mark for two contemporaneous dry runs on
  one owned, sealed, unchanged store. It is not permission to hold
  liveness proofs across mutations, operations or restarts.
- [DisCoGC, FAST 2026](https://www.usenix.org/system/files/fast26-bian.pdf)
  reclaims contiguous stale space without rewriting valid bytes.
  ZeroS3's current pack body SHA names all pack bytes, including
  records not now reachable. Hole-punching that body is not a
  compatible translation. Price existing whole-packs and rewrites
  first, rather than weakening a pack identity check.
- [TapeOBS, FAST 2026](https://www.usenix.org/system/files/fast26-wang.pdf)
  considers lifetimes when batching writes. Its physical/tape model
  is not directly transferable, and earlier ZeroS3 expiry experiments
  found first snapshot expiry was not the last effective reference.
  A future policy needs controlled roots and actual allocated space
  after expiry, not simulated object deletions alone.

[MA1292](../MA1292/RESULT.md) already shows the difference between
operational reuse and fewer storage bytes. MA1301 separately tests
the small read-only GC/repack case. No new scheduler or format.
