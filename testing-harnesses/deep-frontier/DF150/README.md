# DF150: native writable file trees

ZeroS3 could keep directories only as objects under keys (a rename copies every key, a snapshot lists every key) or as a disk image in a
volume. This adds a real file tree: inodes, names and extents in one copy-on-write map over the same chunks, with handles, atomic
renames, hard links, holes, and a cheap immutable generation per commit. `zeros3 tree` works on it today; the Go API is section 16za of
`zeros3.go`. Contributor to DF151. Pin research/next 1fc9e1f7, engine de6605d6; own engine blob 0a8fb181.

## Design, and what was compared

- **One ordered map per tree**, keyed by inode number as a Btrfs subvolume is (its on-disk format and `inode.c` were read, and EROFS' for
  inline data). Rejected on structure: directories as nested Merkle trees (no stable inode, no hard links, every change rewrites the path)
  and names as object keys (measured below).
- **Nodes end where a hash of the key says**, so equal maps have equal trees and a bundle or a check can compare digests. Small commits
  store one overlay run, as volumes do: 655 bytes of map per one-file commit at 3,000 and at 400,000 files. Without runs: 32 KB at 100,000.
- **File data are the chunks of a PUT**, in extents. A 4 KiB overwrite in a large file stores 4 KiB. Joining every small neighbour
  (development data, `raw/dev.jsonl`) wrote 5 times as much for little (dropped); rewriting what is left of a chunk at a quarter cut the space held from 2.25 to 1.49 times
  the file for 12% more writes (kept); at a half, 36% more writes (dropped).
- **Generations are typed roots like volumes**: same publication, live graph, retention, forks, readers, tiers, repair. The shared code
  now serves both kinds. Store feature `filetrees`; older engines refuse the store (tested with the pin's binary).
- **Contract** (docs/OPERATIONS.md, docs/ARCHITECTURE.md, header of 16za): one writer; every operation is atomic in the working state; a
  commit makes all of them durable. Handles follow the inode; an unlinked open file stays readable and writable, is in no generation, and
  ends with its last handle or a crash. Refused or absent: devices, FIFOs, xattrs, ACLs, atime/ctime, permission checks, preallocation.

## Results

Two held-out runs, plans written before their inputs were fetched (`raw/frozen.md`); three interleaved rounds, the tree arm twice (A/A).
The first run (`raw/hold1.md`) refuted three expectations: later syncs took 1.86 times the CPU of objects, commits slowed down 2.5 times
at 400,000 files, a log kept 21 loose pieces. All three were fixed; the second run used new inputs (`raw/hold2.md`), medians:

| | tree (A / B) | one object per file + snapshots | ext4 (hard-linked copies) |
|---|---|---|---|
| Sphinx, 7 releases: settled MB | **7.6** | 11.1 | 59.8 |
| later 6 states: CPU ms, wall ms | 165 / 177, 138 / 146 | 261, 144 | 174, 197 |
| SciPy, 3 wheels: settled MB | **70.3** | 73.1 | 305 |
| later 2 states: CPU ms, wall ms | 680 / 652, 414 / 397 | 927, 338 | 227, 258 |
| 22,500 small files: create ms, MB allocated | 186 / 174, 1.9 | 767, 9.1 | 344, 93 |
| rename a directory of 90, p50 us | 2.4 / 2.7 | 6105 | 8.6 |
| stat p50 us, one-file durable commit p50 us | 2.3, 782 / 812 | 3.6, 142 | 1.5, 269 |

(Object PUTs are each durable when they return; the tree and ext4 columns are durable at the commit or sync.)

- One file of 72 MiB, 8 KiB random writes: the tree writes 1.14 times what a volume writes, settles to 48 instead of 51 MB, reads
  sequentially faster (239 against 335 ms) and has a worse 4 KiB read tail (p99 300 against 36 us: a read proves a whole chunk).
- SQLite's recorded calls (rollback journal and WAL, 1000 transactions) replay to the exact database.
- Every state of all series read back exactly after gc, repack and reopening (40 tree states compared), and passed `Check`.

**Negative, measured:** a sync costs 1.0 to 1.5 ms against 0.08 to 0.11 ms on ext4 (three barriers and a new root file, as volumes;
publishing that file is three quarters of a commit's CPU), so a database that syncs per transaction belongs elsewhere. A log synced every 4.5 KB writes 5.7 times its
bytes. A commit that folds took up to 93 ms at 100,000 files, about once in 1000 scattered commits. The expected 60% of the objects'
size was missed on Sphinx (68%). Sorted listings with attributes are slower than an object listing (46 against 7 us per 90 entries).

## Tests (raw/tests.txt)

18 tests and a fuzz target. The main one runs random operations on a tree and on ext4 together: results, error codes, bytes and link counts
must agree, and every generation is decoded again by a reader written from the format alone; it found two defects that lost data. Others
cover crash cuts, damage, online gc under shared handles (race), the live graph, bundles, handoff, managed backup, protection sets, peer
repair, and the optimizer. Both storage modes pass with all of DF140 and named neighbours; 12 planted defects are caught. No gate was run.

## Limits

- Offline CLI and in-process Go API only: no HTTP route, no mount. One process, one writer per tree. All handles share one lock.
- `export` sets no times on symbolic links (the standard library cannot). JSON batches take only UTF-8 names; listings add `path_base64`.
- An unlinked open file's extent list is held in memory, about 100 bytes per 64 KiB. Crash tests are process cuts, not power loss.
- Snapshots, `replicate`, `sync` and `fork` never carry trees; `tree bundle-export` moves one generation.

## For DF151

- New: root kind `filetrees/<uuid>/<generation>.zft` (`ZS3FTREE`), nodes `ZFN1`, bundle `ZS3BFTR1`, feature `filetrees`, command `tree`,
  report fields `filetree_root_count`, root category `filetree`.
- Changed in 16z: `rootKind`, `publishRoot`, `removeRoots`, `rootGenerations` (both kinds), `volParsed.blen`, `writeRootBundle` and
  `openRootBundle` (split out of the volume bundle, bytes unchanged), `captureVolumes` (now also trees). In a capture a zero `volGeo` means a tree.
- For the projection: `FileTreeOpenReader`, `Walk`, `Open(...).ReadAt`, `Extents`. A file written in order has the chunks of its PUT, so an
  exporter can build the manifest from `ftView.extents` when no extent is partial, inline or missing, and must read and cut otherwise.
- 19 new names have no recorded cost (times in `raw/tests.txt`). Regenerate the source map and producer stamp on the combined tree.
