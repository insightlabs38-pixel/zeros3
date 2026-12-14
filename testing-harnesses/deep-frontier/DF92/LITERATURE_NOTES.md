# DF92 literature and implementation notes (read before the design; what changed the hypothesis)

- **Douglis et al., FAST'17 (physical GC in Data Domain), §3.** Logical enumeration walks the namespace and costs
  with logical size and file count ("for small files, the overhead may be as large as the enumeration time itself");
  physical enumeration iterates the fingerprint-to-container *index* and container *metadata regions* sequentially, so
  it costs with physical capacity. Liveness never comes from the physical pass ("live chunks will never be
  misidentified as dead"); duplicates are resolved by keeping one live *instance* (Filter phase). Lesson here: the
  loose-file sweep was a namespace walk of 65,792 tiny directories; its physical counterpart is an index of what
  exists, consulted against the mark's live set, with each candidate's identity re-checked at the file itself.
- **Rosenblum & Ousterhout, LFS (TOCS 1992), §3.6/§4.2.** The segment usage table is maintained *incrementally* by
  the only writer (set at segment write, decremented on delete/overwrite), checkpointed, and repaired at roll-forward
  from the log; the production system discarded post-checkpoint state at reboot. The segment summary carries an
  identity (inode + version uid) so the cleaner checks liveness without scanning. Lesson: an incremental inventory is
  sound only with a single writer and a recovery path. Loose-file renames are not journaled, so a persisted inventory
  would need its own fsynced log on the PUT path; a process-memory inventory rebuilt by one listing after restart is
  the LFS "discard and rebuild" choice without the roll-forward cost.
- **Gupta, Mumick, Subrahmanian, SIGMOD'93 (counting/DRed), as used by DF82.** Candidates = present − live is a
  difference view; DF82 already maintains live counts. Present is a *set by path* (one name per directory entry), so
  no multiplicity is needed; a digest present at two paths is two entries (odd paths keyed by path). Fallback to
  recomputation (full listing) on overflow, restart and explicit passes, as the paper's recompute fallback.
- **Linux/Go directory semantics.** `os.ReadDir` = openat(O_DIRECTORY) + getdents64 until 0 (8 KiB buffer, so ≥2
  calls even for one entry) + close, then a sort; `filepath.WalkDir` adds an lstat of the root only (d_type avoids a
  stat per entry on ext4). strace of a 20k quiet pass: 17.5k openat/close + 35k getdents64 from the walk (~70k
  syscalls) plus 20k newfstatat from the mark's loose-chunk checks (raw/strace-*). readdir returns every entry present
  for the whole listing; an entry created or removed meanwhile may or may not appear, which is why publications are
  recorded *and* drained before a listing. A directory's ctime/mtime would flag changes cheaply but is a change
  notification (coarse timestamps, clock steps), not a proof; it is not used.
- **perf-book ch. 2 (noise, A/A, active benchmarking), 8 (compact data, fewer allocations), 13 (Amdahl: the parallel
  loose-chunk stat cannot hide the serial walk).** Measured with interleaved fresh processes, A/A arm, syscall counts
  one level deeper than wall time.
