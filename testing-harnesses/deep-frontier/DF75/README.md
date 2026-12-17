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
- **Units are the default writer of new J1 stores**: FORMAT.json `"publication": "txn"`, fenced by txnpub at the first owner
  open; fenced stores keep units; other stores stay split. `ZEROS3_PUBLICATION=txn|split` overrides per process
  (`txnWanted`, `txnInapplicable`: J2 journals and stores without small-object segments stay split, with a log line).
- **Acknowledgement contract**: a failed frame write after a durable unit is reported (outcome unknown, journal poisoned,
  redone by the next owner open), never acknowledged, so every acknowledged commit has its frames in visibility.log.
- **Shared views** (`txnSharedView`): journal first, units second; units past the replayed end V are in flight when the
  ack watermark proves no frame was lost (same boot or sync mode); otherwise, or when V cuts a group, the opener waits
  boundedly (~190 ms) for the exact frames and applies to that later commit boundary, else reports degraded.
- **Failure containment**: a failed segment fsync whose cut back is itself synced fails only that batch (as DF56 did for
  ENOSPC); a failed fsync before a seal is never retried to retire units (Linux may clean failed pages): it blocks later
  seals of the process and poisons the journal (`sealSyncFailed`).
- **Redo** reads only unsealed journal bytes to decide; the full logical journal is verified only when redo must write.
- **Scan memo** (`segScanMemo`): unit collection, segment recovery and read-only indexing share one scan per unsealed
  segment per open (exact stat match for owners, prefix for shared opens).
- **Bounded unit groups** (`rootGroupCut`): a group's records are capped at the segment batch bound, cutting only between
  submissions, so mid-size objects do not form one oversized write+fsync.

## Results (raw/; 4 vCPU, interleaved rounds, A/A = splitA vs splitB)
- iobench PUT, 7 rounds (`ab7-summary.txt`), txn vs split: c16 device bytes 0.80x, device writes 0.46x, p50 0.87x, wall
  0.90x; s4k 0.57x / 0.44x / p50 0.84x / wall 0.85x; m256 writes 0.41x, p50/wall within A/A noise (±5%); big (2 MiB)
  writes 0.88x, latency neutral. A/A spread ≤5% except p99. CPU/op 0.85–1.07x.
- Footprint (`footprint.txt`): +2–6% bytes before repack (units are segment records); after repack c1/c16/v4 equal within
  0.1%; random-content store +6% (5.31 vs 5.00 MB) because unit records stay in packs until gc. Verify OK in all cells.
- Live shared opens against a running owner (`live-shared-open.txt`): incumbent txn degraded 3/118 opens; DF75 0/125,
  open p50/p99 within noise of the incumbent txn writer. Split writer unchanged.
- Open scan memo (`open-scan.txt`, 22.8 MB unsealed segments): 96 → 73 ms median owner and shared open.

## Rejected or not pursued (evidence)
- Group byte bound h64 (64 KiB) vs segment batch bound vs none (`ab3-screen.txt`, `ab7`): h64 cost m256 latency (+8%) and
  device writes; no bound gave similar medians but an unbounded single write; the segment batch bound was kept.
- Pipelining the next unit write behind an in-flight fsync (Aether): no durability ordering benefit, couples failures.
- Reader-side hot-journal repair: read-only tools must not mutate; a reader confirms or reports degraded.

## Compatibility and tests
- Older builds refuse a fenced store (txnpub, unchanged since DF56); a new, never-owner-opened store has only the ignored
  `publication` marker. Legacy split stores keep the split writer. Old-build tests that check other fences pin
  `ZEROS3_PUBLICATION=split`; split-barrier tests pin the split writer (`splitJournalWriter`).
- New `zeros3_df75_test.go`: writer selection, shared open confirms an in-flight unit / degrades an unconfirmed one,
  partial-group view, seal-sync failure blocks retirement, root group cut; DF56 fault tests updated to the ack contract.
  Env-gated: `TestDF75SharedOpenAgainstLiveWriter` (ZEROS3_DF75_PROBE), `TestDF75OpenScan` (ZEROS3_DF75_STORE).
- Recovered and finished by the DF77 odd owner after the DF75 lease expired; focused tests and a targeted race run of
  section 4e are in `raw/tests.txt`.
- Integration (`raw/integration-*.txt`): the first `validate.sh fast` found 25 failures from the new default. One was a
  real defect: a unit-published PUT built its representation (`prepare`) before the unit's segment commit wrote the
  request's records, so the build found no chunks and the optional root was skipped; `prepare` now follows the commit,
  as for transfers. The rest were test assumptions: zero-payload fork/dedup accounting now counts unit records exactly
  (`txnUnitBytes`, as DF75 did for copy/restore); two journal-damage tests pin the split writer they damage; the
  checkpoint-suffix count test holds its overlay below the consolidation limit (a background publish raced Close; the
  state was exact in every failing run). Then fast PASS, affected regression PASS, authority 2099 pass / 0 real fail.
