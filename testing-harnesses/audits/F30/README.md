# F30 unified object/file/block storage (research)

Verdict: F30_COMPLETE (research only; no production lanes ran, the engine seam patch is not production-ready).
Worth building now: a block volume as a copy-on-write extent map whose root is one small record published through the
engine's own root commit. Later: a file system on one namespace root. Not now: per-workload adaptive layout policy and
per-inode roots. Three engine changes come first (typed-root closure in every GC path, no automatic history for typed
roots, safe multi-root units); without the first, today's GC deletes live volume data and reports no issue.

Pin: research/next 4074ce8cc838 (DF80+DF81), go1.27.5, 4 vCPU host, ext4. Inputs read: F28 (07e4b7d70), F29 (7964ec303)
READMEs, code and raw files; perf-book c880e397 ch 2, 8, 9, 13; NBD protocol, FUSE io modes, WAFL/FlexVol, LFS,
BetrFS, Ceph (OSDI'06), CrashMonkey/ACE (OSDI'18), GogetaFS (FAST'25). Rules frozen in `code/FROZEN.md` (commit
6abda5bd7) before any evaluation run; three post-freeze prototype fixes are listed there and every final number below
comes from one binary (frozen4) run after the last fix. Labels: measured / modeled / simulated (generated workloads).

## What was built (code/, tag f30lab, 6 test files on the pinned engine + `patches/` seam of 17 lines)
- Typed roots: a root is a single-chunk object (content type application/x-zeros3-f30-root) in bucket f30-xr, committed
  with its new records in one publication unit via `submitRootCommit` (txn mode: one segment commit). No second CAS,
  allocator, journal or GC. Root identity = SHA-256 of the small root record; S3 object digests are unchanged.
- Families: (a) whole-object replacement (engine ingest + commit per flush, CopyObject snapshots); (b) COW radix
  extent map (page 4-64 KiB, fanout 64-256, path copy, holes, atomic root swap); (c) log overlay (patch records referenced
  from the root, folded into the map at a seal threshold); hybrid `dyn` switches (c)/(b) per flush.
- Block volume: capacity, 512 B sectors (misaligned refused), sparse, partial writes, WriteZeroes, Trim (whole pages become
  holes), Flush and FUA (one root per flush), snapshots (root copy), reopen; per-volume lock; a failed commit fences the
  handle until reopen. File system: inodes, dirents, create/unlink, rename (cross-dir, replace, EINVAL/ENOTEMPTY rules),
  hard links/nlink, open-unlinked (orphans reclaimed at mount), partial r/w, truncate, holes, chmod/mtime, fsync = one
  namespace root (COW B+tree) or per-inode partition roots (multi-root unit). Independent oracles: byte model and a
  pointer-tree POSIX model compared op by op (error class and final dump), plus fsck.
- Crash harness: child processes killed at engine hooks, then as-killed plus persistence-subset cuts of unsynced bytes.

## Results (confirm sets unless marked dev; raw/)
- H1 block vs whole-object (measured, rand4k 160 ops, 3 interleaved reps): **confirmed**. Device bytes/flush: extent map
  34.2-34.7 KB at 16/64/256 MiB; whole object 2.94-3.57 MB (86-103x more). CPU/flush 0.28-0.33 ms vs 56/230/839 ms
  (200-2560x). Whole-object cold 4 KiB read p50 8.5/54/209 us vs 5.6-7.7 us. The extent map's cost does not grow with size.
- Block variants (measured, 4000 ops, 1 GiB, 3 reps; device bytes / logical bytes = WA). Default tree-4k-f64:
  rand4k WA 1.31 (42.8 KB/flush, 9.0 KB metadata, read p50 10.7 us, 1.86 records/read); rand512 6.51; seq 1.03 (4.29 MB/flush,
  CPU 35 ms/flush); burst 0.99; churn 0.29. Larger pages cut metadata but multiply data rewrite: tree-64k WA 9.2 (rand4k),
  67.8 (rand512), read p50 47-53 us. Authentic confirm traces: sqlite update with index WA 1.14 (tree-64k 10.0, best overlay
  1.22), mke2fs -d 0.95-0.96 for every variant. Sparse 1 TiB: WA 1.32, 3.1 records per cold read. With snapshots every few
  flushes (snap) retained bytes are 1.33x current for tree-4k-f64 (history included). All 264 runs match the byte oracle.
- H2 overlay (measured): **confirmed**. log-64k-s4m WA 1.61 on rand512 (13.2 KB/flush) vs 6.51 for the map, but 7.58 vs
  1.31 on rand4k. The read cost moves to open: 2.1 MB loaded and held in memory, open 7.5 ms (map: 38 us, 0 B).
  With a 1 MiB seal the overlay never beats the map by more than 3% (seq) and loses on rand512 (WA 9.6-31.6).
- H3 adaptive policy, F28 premise (measured): **rejected**. Screen-and-pick on the first quarter gives geomean WA 2.07 over 9
  confirm workloads vs 1.19 for the single fixed variant chosen on dev (tree-4k-f64, also the default): 1.73x worse. It picks
  unsealed logs whose fold cost lands after the screen (rand4k 7.62 vs 1.31, burst 7.07 vs 0.99), and its read constraint flips
  between runs on timing noise. Hindsight-best per workload is 1.02, so the headroom (15%) sits almost entirely in sub-page
  random writes. This agrees with F28 (calibrated model beats search) but no layout cost model exists yet.
- H4 crash (measured, 288 cases, 1008 recovered states): single root per publication has **0 wrong states** in txn and
  split modes (blk-tree, blk-log, blk-sync, fs-root). Per-inode partitions show 9 wrong states in split mode (torn group:
  missing inode, misparented directory) and 0 in txn mode, as predicted. **Partly rejected**: in split mode a garbage tail
  in the unsynced final journal frame makes the store refuse to open (36 of 36 such cuts, every target; txn mode recovers).
- H5 lifecycle (measured, 376 flushes on 256 MiB): **confirmed**. Without the typed-root closure, gc+repack shrinks the
  store from 17.8 MB to 1.2 MB, reports 0 issues, and the volume is unreadable (missing chunk) at every prune setting.
  With the closure: digest intact, 0 issues.
- H6 history coupling (measured): **confirmed**. Each flush archives the previous root: 375 history roots, retained
  15.9 MB vs 8.3 MB current; nothing is reclaimed until prune. Prune KeepLast 0 + gc+repack: 9.7 MB (1.16x current).
- H7 file system publication (measured + modeled): **partly rejected**. Per-inode roots write less metadata per sync
  (random 2.9 vs 7.4 KB; storm 5.9 vs 15.3 KB, a 61% saving, not < 20% as predicted) but publish 10x the roots and
  2x the barriers (368 vs 184; 3026 vs 1516) and tear under split mode. 16 KiB nodes cost 1.08x (random) and 3.2x (storm)
  the metadata of 4 KiB nodes. Modeled journal-record namespace: 387 and 314 B/sync, 1/19 and 1/49 of a root swap.
  Authentic traces (git clone+checkout, tar+rm -rf) match the oracle; they issue one sync each.
- H8 disk full (measured, ENOSPC with short writes at the segment seam, 32 cases): **confirmed**. Error surfaced, second
  flush on a full disk fails, reopen shows the last acknowledged state, reachability and fsck clean, work continues.
- Multi-root units (measured): a 2-member submission commits A and fences B (partial); a record carried only by the failing
  member is not written while the surviving member is published and references it (dangling). Units over ~512 roots exceed
  the 256 KiB record limit and must be split, losing group atomicity.
- Mixed contention (measured, one store, 6 s, 3 reps, host otherwise idle): 256 KiB object PUTs, 4 KiB FUA volume writes and
  file create+fsync+rename+sync together keep 0.64x, 0.46x and 0.40x of their solo throughput (median 368, 1224, 615 ops/s)
  and p99 rises 3.9x, 3.9x, 4.6x (12.1, 3.6, 9.9 ms): every interface shares one commit lane. Combined barriers 13.7k vs
  about 42k when run apart, so the shared journal batches syncs across interfaces.
- A/A: byte counts differ between repetitions by <= 1e-4 relative on most rows and 3.2% at most (seq, tree-4k-f256),
  from engine maintenance timing; times use the frozen max(10%, 2x A/A spread) rule.

## Ranked risks
1. GC deletes typed-root data silently (H5). 2. Automatic history doubles retention per update (H6). 3. Multi-root units
are not atomic and can dangle (T2a/T2b). 4. Split-mode refuse-to-open on a garbage unsynced tail (availability).
5. Overlay memory and open time grow with the seal threshold. 6. Layout policy chosen by short trials is worse than a default.

## Reuse vs new, and MVP sequence
Reused unchanged: CAS records, segments, txn publication, journal, root commit fencing, reachability, gc+repack, prune.
New: typed-root content type with closure callback (seam in `patches/`), extent map, namespace B+tree, oracles.
MVP: (1) closure registry used by full scan, DF49 incremental graph and verify -deep, plus fencing the typed-root bucket
from S3 writes; (2) typed roots without automatic history (explicit snapshot roots); (3) block volume library on tree-4k-f64
in txn mode only; (4) one-root namespace file system; (5) later: sub-page overlay with an on-disk patch index and a
seal-aware cost model; no per-inode roots, no NBD/FUSE until (1)-(3) are qualified.

## Gaps (not done)
- Closure seam covers the full reachability scan only, not the DF49 incremental graph or verify -deep paths.
- No NBD/FUSE front end; no concurrency inside one file system (operations serialized); no symlinks or xattrs.
- Crash kills are at engine hooks in one process plus simulated cuts, not power loss on real devices; GC ran one seed only.
- Journal-record namespace variant is modeled, not built. The policy chooser covers block layout only.
- Mixed-contention runs measure one host with one store; no CPU quota or cgroup isolation.
