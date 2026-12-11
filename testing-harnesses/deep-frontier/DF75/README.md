# DF75 · Transactional publication: units become the default writer of new stores

**Baseline:** `research/next` 6a060cad0 (DF73_DF74_INTEGRATED). **Candidate:** see STATE.md. Host: 4 vCPU Firecracker guest,
virtio disk, ext4, no CPU PMU, fsync issues no device FLUSH here (F22): "durable" below means the Linux fsync contract plus
process-kill images and persistence-subset images, never real power loss.

## State model (split vs units; durable ≠ visible ≠ in page cache)
- Split: request records → segment write+fsync (durable) → root group: journal frames written (in page cache, **visible**
  to a shared reader) → journal fsync (durable) → watermark → apply → ack. A reader can see a frame before it is durable,
  and a failed journal fsync is rolled back after the fact.
- Units (section 4e): root group: members' records + unit (exact frames, offset, sequence, 32-byte predecessor, HMAC) in
  one segment write+fsync (durable; the segment's re-hashed prefix rule makes a valid unit imply its records) → frames
  written (visible) → watermark → apply → ack. visibility.log is fsynced only before a seal; until then the unit is the
  durable copy. Minimal durable facts before ack: the unit and every record it references; a CRC/HMAC proves identity, the
  segment fsync proves persistence. DF75 adds: **no ack without the frames in visibility.log** (a failed frame write is
  reported, outcome unknown, and redone by the next owner open), so every journal frame a reader can see has a durable unit.

## Literature → design (what transferred, what did not)
- SQLite WAL: a commit becomes visible at the reader's end mark; readers never see frames past the last commit frame, and a
  checkpoint (our seal) may not retire WAL content a reader or recovery still needs. Transferred: the reader snapshot is the
  journal prefix at a commit boundary; retirement only after the journal fsync. Not transferred: hot-journal rollback by a
  reader (it needs an exclusive lock and writes); ZeroS3's read-only tools must not mutate, so a reader proves or refuses.
- SQLite atomic commit "garbage in the journal" and DFSCQ (SOSP'17 §3, "Exposing uninitialized data"): ext4's checksummed
  one-barrier commit was unsafe because the checksum covered the log, not the data blocks it published. A unit is safe with
  one barrier because recovery keeps only the longest prefix whose every record re-hashes, so the unit's validity covers its
  records (records elsewhere were durable before they could be deduplicated against). DFSCQ's block-reuse rule maps to
  "units retire only after visibility.log is durable"; its metadata-prefix spec is what a reader's snapshot must be.
- fsync failure: SQLite and DFSCQ assume fsync either persists or reports; Linux reports a writeback error once and may mark
  the pages clean. Two rules followed: never infer durability from a failed fsync, and never retry one to claim old pages.
- Aether (VLDB'10) flush pipelining / early lock release: the commit queue already accumulates the next group during the
  fsync and readers do not wait for it; pipelining a second unit write behind an in-flight fsync of the same file buys no
  durability order and couples failures. Not pursued.
- Book Ch. 13 (critical path, granularity): the group leader holds the commit lock across one fsync; group size, not
  thread count, sets throughput, so the group bound below is a resource bound, measured latency-neutral.

## Changes (zeros3.go section 4e, segments, journal, open)
TODO

## Results
TODO

## Rejected or not pursued (evidence)
TODO

## Compatibility and tests
TODO
