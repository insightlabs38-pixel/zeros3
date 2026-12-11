# LR463: one durable representation, less transient metadata work

## Primary evidence

- [GogetaFS (FAST 2025), §§4.3–4.6](https://www.usenix.org/system/files/fast25-pan.pdf)
  persists logical and dedup mapping together and reconstructs its global
  lookup from authority rather than requiring a second ordered commit.
  The useful transfer is to distinguish reconstructible views from
  authority. ZeroS3 already has one authoritative mutation journal;
  repeating in-memory preparation around it is the nearer opportunity,
  not merging locator/pack indexes or weakening its hash checks.
- [DJFS (FAST 2025), §§5–6](https://www.usenix.org/system/files/fast25-yoo.pdf)
  reduces lock and transaction conflicts with per-directory
  transactions on CMM-H SSDs. Cross-directory transactions still need
  ordering. S3 prefixes are not an isolation proof: snapshots,
  shared content, GC, and retention cross prefix boundaries.
- [DeLFS (OSDI 2026), §§4–5](https://www.usenix.org/system/files/osdi26-ahn.pdf)
  separates deferrable from critical work and distributes ownership of
  kernel LFS resources; its reported scale is on a 128-core host.
  ZeroS3 already releases the reader mutex over journal I/O. Instrument
  prepare, queue wait, append/sync, and apply separately before assuming
  global commit ownership is the bottleneck on a small VM.
- [PromTCS (FAST 2027 accepted abstract)](https://www.usenix.org/conference/fast27/spring-accepted-papers)
  reports a metadata-driven parallel WAL. It is a follow-up lead only:
  the accepted abstract is not evidence about exact recovery ordering
  or about sharing a queue with ZeroS3 foreground mutations.

## ZeroS3 implications on DF69/70

MA1317 retains one borrowed JSON frame only until synchronous commit;
replay and producer identities are unchanged. It is a qualified
same-format alternative, not an implementation of any paper. Separate
tests compare owned-versus-borrowed buffering at the production
256 KiB payload target. MA1320 then tests using the already-built
typed values for application, falling back to decode when JSON name
normalization is needed. Replay keeps its strict wire decoder.
MA1321 separately considers flattening the local retirement digest
scratch without altering any retirement order or set.

If serialization remains dominant, test prune-scoped scratch for the
*plain* journal assembly path. The existing reuse for grouped journals
is a different mechanism and does not justify retaining a wide buffer
in every ordinary store. Keep append boundaries, checksums, failure
semantics, watermark, and sync count invariant. Measure clone/reopen
byte evidence and include a short-history control before proposing
sharding or a larger frame target.
