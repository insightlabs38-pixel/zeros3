# DF104: shared metadata, reachability and recovery frontier

Baseline research/next fd67455d (DF103_COMPLETE, engine tree d2829c31). Even contributor; DF105 integrates and
publishes. No on-disk format, lock order or commit-path interface changed. Evidence: raw/ (costmap.txt; ab-*.txt are
interleaved A/B against the baseline binary, with an A/A copy in ab-scan/mpu/shared); lab: code/ (tag df104lab).

**A. Cost map** (raw/costmap.txt). Three costs dominated:
- Reachability passes decoded every snapshot in full although DF89/DF93 already held validated root tables.
- Namespace replay grew without bound when the overlay row trigger never fired (overwrites and prunes).
- Shared opens read and HMAC'd every segment record to find units.

**D. Byte-debt checkpoint** (nsDebtDue). This is LFS-style. A generation checkpoint is also due when the journal
suffix past the bound checkpoint reaches max(16 MiB, current checkpoint bytes). Replay is bounded by bytes, and
checkpoint bytes written stay about one per journal byte. The trigger reads Journal.end, an atomic mirror of
writeOffset stored at every advance. It takes no Journal.mu under Store.mu, and publication uses the unchanged
nsConsolidate(true), bind and adopt path. Receipts (raw/ab-debt.txt; reopen ms and alloc, baseline -> candidate):
- one hot key, prune every 1000: ~380 -> ~145 ms, 224 -> 45 MB; suffix 51 -> 0.8 MB; 3 checkpoints of 87 KB.
- 4k keys, prune every 5000: ~580 -> ~250 ms, 310 -> 96 MB; suffix 60 -> 9.8 MB; checkpoints of 1.2 MB.
- 40k keys, 440k PUTs, all versions retained: neutral at ~565 -> ~540 ms (0.95x) and 267 -> 258 MB, plus 35 MB of
  checkpoint on disk. The 17 MB suffix touches every key, and each first touch merges ~11 retained versions
  (~5 us/key; IDEAS). Replay cost per key, not per byte, dominates here.
- Fill time and CPU are within run-order noise (5%) in two order-swapped rounds.
Tests: TestDF104DebtCheckpoint (bounded suffix, amplification ≤ 2, off switch, concurrent writers) and
TestDF104DebtCheckpointCuts (child killed at 6 publication hooks; recovered state equals the acknowledged prefix).
Mutants killed: trigger disabled; size term dropped (amplification 14.3).

**B/C. One validated root table for every scan.** verify, gc, stats, deep and the live-graph build now take snapshot
roots from scanSnapshotRoots, the DF89/DF93 memo. That memo is rebound to the frame SHA-256 and page digests on every
reuse, and its table is attached only when the entry count equals the decoded catalog. Graph snaps come from the same
table (newGraphSnapRoots, the same cap and UUID rules as newGraphSnap).
- reachOpts.fullSnapshots keeps the full decode as the test oracle.
- Steps are presized once.
- Multipart capture copies part pointers of sessions with parts only (reachUpload: MA3268 revalidated, one step).
- MA3276 is ported: verifyBodiesDeep builds its locality order only when some record has delta bases.
- analyzeManifest validates binary/compact manifests without materializing text and keeps only the hex object digest.
  Validation is identical: same decoder, text off.
Deep verification's physical reread and damage visibility are untouched; the snapshot session witness is unchanged.

Results, s20k (raw/ab-scan.txt, ab-textfree.txt):
- warm verify/gc: ~300 -> ~185 ms; 132 -> 57.8 MB; 732k -> 242k mallocs.
- deep: 140 -> 65.7 MB.
- warm stats: 77.6 -> 61.6 MB (before the text-free decode).
- cold stats: 137 -> 112 MB.

Multipart at 65,536 sessions (raw/ab-mpu.txt):
- all empty: 56.5 -> 2.4 MB, ~115 -> ~30 ms CPU.
- 1 in 7 populated: 79 -> 24 MB, ~250 -> ~130 ms.
- all populated: 223 -> 162 MB, CPU equal.

The populated row is where MA3273/MA3278 regressed. Sparse and dense now cost no more than the incumbent, so no
switch between representations is needed.

Equivalence: TestDF104ScanSnapshotTables runs legacy and paged formats. Every mode and the graph build equal the full
decode, cold and warm, across ten states: clean, flipped, truncated, restored, missing page, page restored, stray
file, same ID replaced, deleted, zero table budget. Mutants killed: memo trusted without frame comparison; graph root
digest altered; object digest dropped from analyzeManifest (DF82/DF49/DF55 fail).

**E. Shared-open unit reads** (txnUnitsOf, D77-U).
- scanSegmentFile records entries whose validated payload has the unit magic and length (the incumbent's filter).
- readTxnUnits reads only those entries, in coalesced windows (gap ≤ 64 KiB, window ≤ 1 MiB), into one arena per
  segment, with one reused HMAC.
- txnSharedView still compares every covered unit byte-for-byte with the journal, through a windowed read, and keeps
  the same refusal.

Results, 40k units (raw/ab-shared.txt):
- shared open: ~198 -> ~130 ms, 222 -> 140 ms CPU, 115 -> 87 MB, 401k -> 161k mallocs.
- txnUnitsOf alone: ~145 -> ~83 ms, 96 -> 67 MB.
- Coalescing reads 7.4 MB more (gaps between units).

TestDF104SharedUnits checks:
- units equal the read-every-record reference, intact and after record damage;
- a forged authentic unit at a covered offset with other frames makes the shared open refuse the pending suffix.

Mutant killed: covered comparison always true.

**Regression** (focused, on the final code; raw/focus-*.txt):
- D and E, non-race: Checkpoint|Namespace|DF100Prune|DF77|Generation|HistoryPrune|Prune|DF75|DF56|Txn|Shared|Segment|
  Seal|Redo|Unit.
- B/C, non-race: DF93|DF89|DF82|DF49|DF48|Graph|Snapshot|DF97|Stats|Verify|GC|Multipart|Reach|Mark|DF104|Manifest|DF71.
- Race: TestDF104|TestDF75Shared only.

**Interfaces for DF105** (all internal; no on-disk change; older and newer binaries open each other's stores):
- Journal.end: an atomic mirror of writeOffset. Keep it stored at every advance if the append path changes.
- nsConsolidateAt also fires on nsDebtDue (Store.mu held, no Journal.mu). nsState gains pubEnd/pubBytes, set by
  nsAdopt and nsSwap.
- reachOpts.snapRoots is replaced by fullSnapshots (inverted).
- maintEpoch.uploads, maintMark.parts and journalRoots' parts are []reachUpload.
- segScan.units is added. readTxnUnits takes the unit indices. decodeTxnUnitMAC is added. decodeCompactManifest takes
  an obj out-parameter, through decodeBinaryManifestObj.
- snapMemoAttachRoots takes the caller's table.

Excluded lanes were not run. Source map, toc_check and rgProducerSource were regenerated; producer sums are unchanged.
