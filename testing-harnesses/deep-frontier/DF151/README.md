# DF151: files straight from bundles, tar streams, exports from a running server, and group integration

Getting files out of a backup meant importing the bundle into a new store and exporting from that: every byte stored twice, and
one fsync per file. Exporting a snapshot at all meant stopping the server. Now (sections 15l and 15m of `zeros3.go`):

- **Bundles are read in place.** `bundle list`, `cat` and `extract` open a full bundle, its deltas in any order, and volume bundles as a
  read-only store. A chunk, manifest, descriptor or volume root is looked up in the files where a store would look in its packs, so
  the ordinary readers and exports run unchanged, with every digest checked. Memory: 56 bytes per chunk record. Nothing is imported.
- **One syncfs, then an fsync per file.** The fsyncs then find nothing left to write, and still report errors.
- **Tar streams** (`-tar FILE|-`) from snapshots and volumes, in one pass without staging; holes use the GNU sparse 1.0 form.
- **Online export.** `GET /_zeros3/v1/export` streams a bundle or a tar while the server works. The snapshot is pinned
  (deletion answers 409), and the request leaves the maintenance epoch, so gc and repack go on under it. A failure after the
  first byte breaks the connection; the client publishes a file or a directory only after its digests match.
- **Holes** for blocks of zeros, and `-portable` refuses names Windows cannot store. Key catalog, strict mode and formats are as before.

"Atlas" G2, C, R3, R10 and P8 are cited by the assignment but are in no branch; F46, DF140 and the current source were used instead.

## Results

Inputs and rules were fixed before reading them (`code/HOLDOUT.md`); medians of three interleaved rounds; all rows in `raw/holdout.md`.
Pin: import, then export; its two series are the A/A. Every run of the new path is outside both. Results compared with the source each time.

| restore from bundles | pin (A/A) | in place | in place, tar to `tar -x` | `tar.gz`, unchecked |
|---|---|---|---|---|
| Python trees, full + delta: wall s / CPU s / MB written | 1.48 (1.47) / 1.5 / 130 | **0.21** / 0.49 / 94 | 0.55 / 0.63 / 96 | 0.62 / 0.63 / 96 |
| Node tree | 3.47 (3.18) / 3.4 / 388 | **0.65** / 1.3 / 300 | 1.29 / 1.7 / 300 | 1.84 / 1.9 / 300 |
| 33 large libraries (adverse) | 1.46 (1.44) / 4.0 / 797 | **1.01** / 2.4 / 579 | 2.31 / 3.4 / 587 | 3.92 / 4.0 / 590 |
| 8 GiB sparse volume, 3 generations | 0.28 (0.28) / 0.5 / 125 | **0.21** / 0.4 / 62 | 0.32 / 0.5 / 62 | |

- The pin also needs room for the store beside the result (33, 87, 206 and 63 MB); the new path needs none.
- Export from a live store: 0.16, 0.42 and 0.59 s instead of 1.09, 3.08 and 0.97. `cp -r` and one sync, unverified: 0.10, 0.29, 0.40.
- Online, on the same 4 CPUs as five clients: GET p50 0.56 ms alone, 0.55 during exports; p99 1.4 against 1.6 (bundle) and 3.0 (tar).
  PUT p99 1.7 against 3.1 and 16, because the export's client syncs its file to the same disk.

Negatives and costs:

- **The held-out files found a defect.** GNU tar unpacks sparse extents by whole 512-byte blocks; holes had ended at chunk edges, so it
  restored three libraries wrongly (Go and Python read them right). Holes now end on block boundaries, the writer refuses others, and a test covers it.
- The first online bundle export compressed on every core and raised GET p50 to 3.3 ms. It now uses one worker: 90 MB/s of content, not 250.
- Memory is higher: 70 to 105 MB instead of 34 to 70, mostly four 4 MiB buffers and the second open store.
- syncfs also writes out what other programs have dirty in that file system, which can take long on a busy one.

## Limits

- One virtual machine, warm cache, a disk with cheap fsyncs. Crash cases: the result appears by one rename; power loss was not tested.
- A bundle must be a seekable file. `list` and `cat` skip the whole-file digest and find payload damage only where they read.
- Names that differ only in Unicode normalization are not predicted; a target that joins them fails the export. No mounts, owners or modes for objects.
- A directory or tar does not go back into a bucket with its ETags; a bundle does.

Checks of this part alone: `raw/tests.txt`.

## Integration of DF148, DF149 and DF150

All three were READY on the common pin 1fc9e1f7 with released leases; merged heads d426e105, ae17ef13 and 6d504c20. Each keeps its own
report, and no contribution was dropped. This part then grew over them:

- **File trees and volumes everywhere.** `bundle list|cat|extract` read tree bundles in place; `tree export -tar` keeps raw names, hard and
  symbolic links, modes, owners, times and holes; `/_zeros3/v1/export` serves snapshots, volumes and trees, also as deltas, and
  `volume` and `tree` take `-endpoint` for it. A tree's directory export also syncs its files together now.
- **A defect of the combination.** DF149 drops a volume's flush logs where a root is removed; DF150 had made that code common to all kinds,
  so removing a file tree failed. Logs are now dropped for volumes only.
- **Shared code.** DF148's chunk lists carry lengths, which replaced DF150's separate length list in the live graph. The importer keeps both
  DF150's split and DF149's refusal to import over flushed edits. Both features of a volume root are recorded before it is published.
- **Not exported:** edits a volume session has flushed but not published. Only committed generations are.

`TestDF151GroupLifecycle` holds the whole: objects, a tree and a volume with an online writer share one served store; pinned views stay exact
through overwrites, commits, pruning, gc and repacking and cannot be deleted; the server exports every root; with the store gone, the
bundles alone give every pinned and later state, in place and imported into another store. `raw/integration.txt` has the checks: 75 tests
in each storage mode, race, planted defects. No format was added here, no producer sum changed. The gains above hold on the combined engine.

## Gates

Engine blob 41fabe8c60e7769a411d3dde0321347790e42840 throughout. Receipts: `raw/gate.txt`.

- `fast`: exit 0, 209 s; 2720 selected, 2427 pass, 293 skip. (A first start stopped after 8 s at the static map check, before any test.)
- **`authority`, once: exit 1**, 855 s; 2999 selected, 2716 pass, 283 skip, and natively 125 selected, 114 pass, 11 skip. No assertion failed. The one
  failure is an unexpected skip: DF149's crash helper `TestDF149HelperProcess` called `t.Skip` when run directly, which the strict lane refuses.
- It now returns, as the other helpers do; the skip policy was not touched and the engine did not change. The helper and the test that drives
  it (24 kills) then passed in both strict lanes. **The gate was not run again as a whole, so this is a failed gate with a focused correction,
  not a clean authority run.**
- Measured costs of the group's 43 new tests were added: 304 of 3124 tests (9.7%) have none; the limit is 10%.
- Not run: race lanes beyond the named tests, root-qualify, qualify.
