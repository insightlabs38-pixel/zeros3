# DF151: files straight from bundles, tar streams, exports from a running server, and group integration

Getting files out of a backup meant importing the bundle into a new store and exporting from that: every byte stored twice, and
one fsync per file. Exporting a snapshot at all meant stopping the server. Now (sections 15l and 15m of `zeros3.go`):

- **Bundles are read in place.** `bundle list`, `cat` and `extract` open a full bundle, its deltas in any order, and volume bundles as a
  read-only store. A chunk, manifest, descriptor or volume root is looked up in the files where a store would look in its packs, so
  the ordinary readers and exports run unchanged, with every digest checked. Memory: 56 bytes per chunk record. Nothing is imported.
- **One syncfs, then an fsync per file.** The fsyncs then find nothing left to write, and still report errors.
- **Tar streams** (`-tar FILE|-`) from snapshots and volumes, in one pass without staging; holes use the GNU sparse 1.0 form.
- **Online export.** `GET /_zeros3/v1/snapshot/export` streams a bundle or a tar while the server works. The snapshot is pinned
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
