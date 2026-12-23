# DF140: sparse volumes with paged typed roots; snapshots as files
Contributor to DF143, which integrates and runs the gates. Pin research/next 8c894147 (engine 93e4d6b1). Own engine: blob d00ac00799d3eb6be07d24aa47177b326d50dda3.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. Frozen plan and claims: raw/frozen.md, written before the held-out runs.
**Outcome: F46's volume root (R1) and its lifetime (R2) are native code, sections 16z and 15l of zeros3.go. Commit cost no longer grows with the volume,
and maintenance stays incremental while volumes exist. Single generations travel as checked bundles (part of R4).**

## What was built
1. **Root.** `volumes/<uuid>/<generation>.zvr`, about 300 bytes, names a radix tree of immutable map nodes (64 entries) and a few sorted runs of recently changed
   rows. Nodes, runs and 4 KiB blocks are ordinary CAS chunks. Holes and explicit zeros are distinct; zeroing 40 TiB stores a node per level.
2. **Commit.** Changed rows join the runs, merged by size; they are folded into the tree when that is cheap or past 4096 rows. Only new nodes are written, hashed and
   checked: the rest is named by the parent's verified nodes. Publication is one rename after everything is durable. `-expect` fences concurrent editors.
3. **Lifetime.** The live graph counts map nodes by reference, so a mark reads the nodes that a commit or deletion changed, plus the one-eighth
   audit slice it re-reads of every live record (DF48). Blocks an open writer has stored are live
   before the commit. An unreadable root or node stops every deletion. verify, gc, repack, tiers, peer repair, `inspect` sharing and backups know volumes.
4. **Bundles** `ZS3BVOL1`, full or against a base; the importer derives the exact chunk set and refuses anything missing, extra, damaged or diverged.
5. **Files.** `SnapshotOpenFile`, `snapshot cat`, `snapshot export` (strict, or `-catalog`), corrected from F46: a folder marker with bytes is refused, not dropped.

## Results
**Commit CPU, ms, at 4 / 16 / 64 GiB, same host** (raw/scale.txt, raw/scale-f46.jsonl). F46's gate was 64 GiB within 2 times 4 GiB:

| | 4 | 16 | 64 | runs per size |
|---|---|---|---|---|
| one block, sparse map, p50 (range) | 0.36 (0.26-0.46) | 0.30 (0.28-0.40) | 0.36 (0.26-0.55) | 9 |
| one block, fully mapped, p50 | 0.37 | 0.36 | 0.30 | 3, 1, 3 |
| 256 random blocks, fully mapped, mean (p95) | 9.4 (55) | 11.3 (86) | 15.2 (156) | 1 |
| F46 prototype, one block, bounded overlay / eager | 1.6 / 8.7 | 9.4 / 18.7 | 40.4 / 69.4 | 1 |

A one-block commit stores about 540 bytes besides the block (F46: up to 124 KB). The first series alone read 0.26 against 0.55 ms (2.1 times), so eight interleaved
rounds were added; the table has all nine. Peak RSS is about 250 MB.
**Held-out traces** (raw/hold.md): medians of 3 rounds (candidate 4, whose own runs spread by up to 44%; no other arm's range touches its range). Whole trace, commit CPU ms / settled MB:

| | volume | F46 prototype | 64 KiB objects | 4 MiB objects | qcow2 CPU / unsettled MB |
|---|---|---|---|---|---|
| ho-go (ext4) | 264 / 57.6 | 457 / 63.7 | 1325 / 71.1 | 2886 / 61.3 | 1490 / 346 |
| ho-sqlite | 240 / 39.7 | 485 / 46.9 | 3490 / 92.5 | 6450 / 144.4 | 5550 / 603 |
| ho-rand4k | 93 / 23.0 | 156 / 22.6 | 3045 / 56.8 | 52548 / 72.8 | 3660 / 497 |
| ho-entropy | 64 / 22.2 | 90 / 21.8 | 2159 / 40.0 | 34079 / 53.8 | 2080 / 331 |

Every generation of every store arm equals the builder's SHA-256 and `verify -deep` is clean; cold 4 KiB read p95 is 0.06 to 0.14 ms. qcow2 ran once, sampled.
**Negative:** a whole image as one object is smaller on ho-go (33.9 against 40.5 MB after 5 generations) at 70 times the CPU; on ho-sqlite it is larger (21.2, 13.7).
**Scheduled mark with one full volume**, CPU ms at 4 / 16 / 64 GiB: 22 / 103 / 424 after a commit, 156 / 675 / 2897 for the full scan that F46 paid each time.

Arms compared on development data: no overlay (path copy on every commit), bounds 1024 to 16384, fanouts 32 to 256, blocks of 4 to 64 KiB (raw/frozen.md,
raw/dev.jsonl, raw/scale-sweep.jsonl). Half of the CPU of a large commit is SHA-256 and system calls (raw/profile.txt).

## Found on the way
- A volume deleted and imported again from a diverged replica has the same name and generation with other content. The live graph took its old references for it and
  would have let gc delete live blocks. Roots removed since the last mark are now read again (the test fails without it).
- Runs past the largest chunk were refused by the segment writer; such a commit folds instead.

## Tests (raw/tests.txt)
19 own cases and 35 named neighbours pass in normal and retire-all mode (27 and 30 s), four under -race (13 s), 45 s of decoder fuzzing (13.6M executions).
They include an independent reader, a byte model per generation, crash cuts at every hook, and refusal by the pin's engine. No gate was run.

## Limits
- The CLI needs an offline store. There is no HTTP API, block device or mount, and one writer per volume.
- Scattered commits still pay the tree: 256 random blocks (1 MB) on a full map write 0.5 to 1.0 MB of map on average, in folds of up to 195 ms.
- The audit slice makes even an idle mark grow with the mapped size, about 0.47 s CPU at 64 GiB fully mapped.
- Snapshots, snapshot bundles, `replicate`, `sync` and `fork` act on named buckets or objects and never carry volumes (docs/OPERATIONS.md); `authority revert -all` keeps the `volumes` feature.
- Crash tests cut the process at hooks. Power loss was not tested.

## For DF143
- New root kind `volumes/<uuid>/<generation>.zvr`; new store feature `volumes`, set by the first volume, never cleared, refused by the pin's engine (tested).
- Volumes are part of the store directory: managed backups and file copies carry them unchanged, and a remote restore was tested. `copyLegacyStore` refuses them.
- `reachabilityScanOpts`, `graphMark` and `graphInstall` gained a volume part. A new root kind or a new way to mark must keep `captureVolumes` after the writer grace.
- `rgProducerSource`, the source map and `srcmap.py` changed; the producer sums did not. Regenerate them on the combined source.
