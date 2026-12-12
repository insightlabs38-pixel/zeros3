# F30 frozen evaluation rules

Committed before any evaluation or confirmation run. Development runs (seeds
and traces marked dev) were used to build and debug the prototype and to pick
the thresholds below; nothing marked confirm was opened or run before this
commit. Results that miss a rule are reported as misses, not re-tuned.

## Sets
- Block generated: dev seed 11, confirm seed 1011 (profiles rand4k, rand512,
  seq, burst, churn, mixed, snap at 4000 ops on 1 GiB; sparse 2000 ops on
  1 TiB; rand4k_sync 1000 ops with FUA). Whole-object comparison: seed 21,
  rand4k, 160 ops, 16/64/256 MiB.
- File system generated: dev seed 21, confirm seed 1021 (random 3000 ops, sync
  every 20; rename/unlink storm 2000 files / 1500 renames).
- Policy: dev seed 41, confirm seed 1041. Crash: dev seeds 1,2 kill at hook
  firings 3,9,21; confirm seeds 1001,1002 at 4,13,27. ENOSPC: dev seed 7 (arm
  after op 120, k 1,2,3,5,8); confirm seed 1007 (arm after op 200, k 1,4,7,11).
- Authentic traces (strace -f -y of real tools, raw/traces, SHA256SUMS):
  dev = tar extract, git init/add/commit, sqlite insert (delete journal),
  mke2fs -d; confirm = git clone + checkout, tar extract + rm -rf, sqlite
  update with index (truncate journal), mke2fs -d of another tree. A first
  capture without fd paths (out-v1) was discarded unopened for the confirm part
  and recaptured; only the SHA256SUMS in raw/traces count.

## Labels
measured = run here on the pinned engine; modeled = arithmetic from measured
inputs (journal-record file system variant, F28 cost constants); simulated =
generated workloads. Every table row carries one of these labels.

## Noise
Byte, record, barrier and root counts are deterministic: repetitions of the same
variant must be identical (A/A check; any difference is a defect). Times are
reported as the median of 3 interleaved repetitions (variant order rotated per
repetition). A time difference is claimed only when the medians differ by more
than max(10%, 2x the A/A spread = max-min over the repetitions of each side).

## Hypotheses (decided on confirm sets)
- H1 (block vs whole-object, measured): on rand4k at 16, 64 and 256 MiB the
  extent-map volume (tree-4k-f64) writes <= 1/20 of the device bytes per flush
  and uses <= 1/10 of the CPU per flush of whole-object replacement; its bytes
  per flush at 256 MiB are <= 2x those at 16 MiB.
- H2 (COW map vs log overlay, measured): the overlay helps only for sub-page
  writes with a large seal: log-64k-s4m has lower write amplification than
  tree-4k-f64 on rand512, and not lower on rand4k. Its read cost moves to open:
  OpenBytes of log variants >= ResidentLogBytes > 0 where the log is unsealed.
- H3 (adaptive policy, F28 premise): the screen-and-pick chooser (first quarter
  of each workload, least write amp among variants with read p50 <= 1.5x the
  fastest) gives a geometric-mean write amp over the confirm policy workloads
  that is <= 0.9x that of the single best fixed variant chosen on the dev
  policy set (lowest dev geomean write amp among variants whose dev geomean
  read p50 is <= 1.5x the fastest). Otherwise adaptivity is not worth it now.
  Regret vs hindsight-best per workload and vs the default tree-4k-f64 are
  reported alongside.
- H4 (crash, measured): with one root swap per publication (blk-tree, blk-log,
  blk-sync, fs-root) every confirm case is class ok in txn and split modes.
  Per-inode partitioned roots (fs-part, fs-part-recs1) show at least one
  wrong-state case in split mode (torn group) and none in txn mode.
- H5 (lifecycle, measured): without the typed-root closure, gc+repack loses
  records of a live volume (read fails or digest differs); with it, zero loss
  and the volume digest equals the oracle at every prune setting.
- H6 (history coupling, measured): every root update archives the prior root,
  so retained bytes grow with flushes until pruned; after prune KeepLast 0 and
  gc+repack the store is <= 1.5x the current closure.
- H7 (file system publication, measured + modeled): per-inode roots write
  fewer metadata bytes per sync than one namespace root on the random workload
  but publish more roots and use more barriers per sync; on the storm (cross-
  directory renames touch two partitions) their metadata saving is < 20% or
  negative. Node size 16 KiB costs >= 2x the metadata bytes per sync of 4 KiB.
- H8 (disk full, measured): every ENOSPC confirm case meets E1-E4 (see
  zeros3_f30enospc_test.go).

## Crash oracle and legality
States = oracle digest after each acknowledged flush/FUA/sync. A recovered
store passes when it opens, its visible state equals state lastAck or
lastAck+1, the reachability scan is clean (typed-root closure on) and the file
system fsck is clean. Classes: ok; refused-open (store will not open:
fail-closed, an availability defect, counted separately); wrong-state
(anything else, including unreadable records). Each kill is checked as killed
and under persistence-subset cuts that only drop bytes written after the last
completed sync of that file: segment cuts at seg-before-sync (back to the size
at seg-before-write, fractions 0, .33, .66, near end, garbage tail), journal
cuts at after-journal-write-before-sync (back to the size at seg-after-sync,
same fractions). Other hooks are checked as killed only.

## Chooser and objective (block)
Objective = write amplification (device bytes / logical bytes); constraint =
cold 4 KiB read p50 <= 1.5x the fastest candidate; candidates = the eight dev
variants. The chooser sees only the first quarter of the workload.

## Post-freeze prototype fixes (rules unchanged)
- 12:13Z: log overlay records were split at 256 KiB, but the store refuses
  records over 256 KiB, so large bursts failed to flush (dev policy run). The
  split threshold is now 128 KiB. Block and policy runs were restarted from
  scratch on the fixed binary; crash, ENOSPC, file system, whole-object and GC
  confirm runs do not reach that size and were kept.
- 12:28Z: each block and file system run now deletes its store when done
  (t.TempDir kept every store until the test ended; the policy confirm run hit
  ENOSPC on the host at 92 GB). The running block confirm run (old binary)
  was kept, with an outside loop deleting finished store dirs; policy confirm
  was rerun from scratch.
- 12:38Z: log entries now come from the merged (disjoint) written ranges of a
  page; overlapping rewrites inside one flush window made one page's entries
  larger than the 256 KiB record limit (confirm mke2fs trace failed in both the
  block and policy runs). This changes log-variant bytes, so block confirm,
  policy confirm, block dev, crash confirm and ENOSPC confirm were all rerun on
  this binary (frozen4). Earlier partial confirm outputs are kept in raw/superseded.
