# DF89 ideas (future work only)

- **Incremental paged publish.** A paged snapshot is rebuilt in full and every existing page is re-read and
  compared before reuse, so publish costs 3-4x the legacy frame even with nothing changed, and 1% random
  change still writes about 58% of pages (keys are spread over every page). Building from the previous
  snapshot's page tree, and trusting only pages whose bytes this process has just validated, would make
  publish proportional to change. It needs a rule for when an earlier validation is still fresh enough.
- **Change-local page layout.** Changed keys land on most pages because pages split by count in key order.
  Content-defined page boundaries (as restic chunks trees by content) would keep untouched ranges on
  untouched pages, so capture of sparse change would share far more metadata.
- **Snapshot listing without one full parse per new snapshot.** The catalog memo makes unchanged snapshots
  cheap, but the first read of each new snapshot still decodes the whole JSON frame (8 MB at 30k keys). A
  small, authenticated summary record written beside the descriptor at publish would make list/show O(1)
  per snapshot from the start; it changes the store format, so it needs a format level and fallback.
- **History checkpoint after large prunes.** Reopen after pruning 360k of 400k versions replays every
  archive record and then every prune frame (0.7 s CPU, 0.4 GB alloc). A history checkpoint written at
  the end of a large prune would bound reopen by what remains.
- **Snapshot-deletion contract of restore.** The pipelined restore keeps the sequential answer when the
  snapshot is deleted mid-run (later entries fail), which costs one extra serial round trip per key: 0.51x
  of the pin's wall time instead of 0.27x at 5 ms RTT (raw/restore-nowitness.txt). Restoring from bytes
  read while the snapshot existed is arguably just as correct; relaxing the contract is an owner decision
  and would change TestFB02_SnapshotSessionDeletedMidRestore's expectations.
- **Batched restore commit.** The pipelined namespace restore leaves about one serial round trip per key
  (relay+commit, in order). A native batch commit carrying many keys with per-key preconditions and
  outcomes would remove most of it, but needs a capability and per-key partial failure inside a request.
- **Restore rerun without duplicate history.** An ordinary rerun republishes equivalent objects, archiving
  one history version per key per rerun (ADR-POL-01, owner decision). If the owner allows "unchanged"
  for equivalent content at restore, reruns would cost only describes.
