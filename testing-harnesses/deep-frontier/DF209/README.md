# DF209: raw disks that follow a volume, and what changed between any two generations

Contributor slot 2; DF211 integrates, qualifies and publishes. Pin research/next 55807f47 (engine 367e0d4c). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. Independent tools: qemu-img 8.2.2, libnbd 1.20, Ceph's `rbd`, e2fsck.

**Outcome.** `zeros3 volume checkout` makes a raw file hold a generation, and later another one or a fork's, with work for what differs, proven by digests, recoverable at every point. The same
differences go to other programs as NBD dirty bitmaps and as RBD diff streams. No store format, store feature or stored state is new.

## What was missing (cost map on the pin)
- The store knew what changed (DF176 `VolumeChanges`), a consumer's raw disk could not use it: `volume export` and `image restore` write a new file; a qcow2 delta reads the whole backing file, or trusts it, and leaves a chain.
- Changes were known within one volume only, though forks share their map nodes, and a changed map was not told from changed bytes.
- NBD offered `base:allocation` only, so programs for incremental backups read everything.

## What was built (zeros3.go, section 16zy; hooks in 16z, 16z2, 16z3, 16zg, 16zn)
1. **Changes between any two generations** of one geometry, forks included; `exact` reads the named ranges and leaves only blocks whose bytes differ. `VolumeChangesFrom`, `GET changes?from_volume=&exact=1`, `volume changes`.
2. **Checkout.** The client reads both maps, proved from the commitments. A receipt beside the file (commitment, inode, size, times) proves the base; without that proof the file is refused, or with `-overwrite` compared by digests. New chunks are collected
   in a log, from elsewhere in the file where it has them, then a durable receipt lists the edits, then they are placed. A cut leaves the old disk or one that the next run completes without the source.
3. **NBD:** `qemu:dirty-bitmap:N` (or `UUID@N`) on exports of generations. 4. **RBD streams:** `export-diff` (v1), `import-diff` (v1, v2), wrong base refused by snapshot name, a cut stream publishes nothing.

## Results (raw/summary.txt; loopback server, sums over the steps, medians of 3; every file compared)
| | scikit-learn 1.4.0-1.5.0 on ext4, 71 MB changed | SQLite, 36 MB scattered | 2 GiB, 38 MB changed (post hoc) |
|---|---|---|---|
| **checkout**: s / received MB / written MB | 0.44 / 70 / 142 | **0.29** / 37 / 101 | **0.20 / 41 / 90** |
| `volume export`, new file (pin) | **0.31** / 128 / 128 | 0.31 / 135 / 135 | 3.67 / 2148 / 2148 |
| `nbdcopy`, new file (pin) | 0.15 / 131 / 128 | 0.18 / 135 / 135 | 1.30 / 2148 / 2148 |
| qcow2 delta, backing compared / trusted (pin) | 0.35 / 0.20 s | 0.67 / 0.52 s | 2.82 / 0.19 s |
| 20 lines of libnbd over the dirty bitmap | 0.28 / 71 / 91 | 0.49 / 37 / 133 | 0.15 / 38 / 77 |
| checkout without a proven base (`-check`) | 0.42 / 79 / 142 | 0.42 / **169** / 101 | 0.73 / 87 / 90 |

**Expectations (code/HOLDOUT.md).** Met: all exact; 80 kills with SIGKILL, no wrong disk; received at most 1.1 times changes and maps (0.97, 0.99); the bitmap client likewise. **Missed:** on scikit-learn it received 0.55 of an export, not half, and took
**longer than an export** (0.44 against 0.31 s): 130 MB over loopback are copied faster than half of them is proved and written twice. SQLite wrote 2.8 times the changed bytes, not 2.6. The gain is with what stays the same: size, or a slower link.
First attempt at scikit-learn was invalid (an empty first state through a file name in the lab) and is kept in raw/.
- `rbd merge-diff` of our single steps gives streams that import exactly; `nbdinfo` and `qemu-img map` name the same ranges as `volume changes` (raw/tools.txt).
- 29 planted defects: 28 caught, five of them only after tests were added. Left: a stamp taken too early, which this kernel's fine file times hide (raw/defects.txt).

## Costs, negatives and limits
- **Without a base a checkout can receive more than the whole disk holds** (SQLite, 169 of 135 MB): only whole chunks have digests, and partly overwritten ones are fetched to compare. Keep the consumer's generation (a view holds it), or compact.
- A sparse staging file at the disk's offsets was built first: freeing its fragments took over 100 ms per step. The log replaced it (SQLite 0.66 to 0.27 s, development data).
- The receipt trusts the file system's times; `-check` does not. A file whose owner, mode or link count changed is compared, not trusted. After a cut while placing, foreign writes to the file are overwritten.
- Room for the changed chunks is needed for a while. The disk must not be in use; only qemu's locks and flock are asked. Files, not devices. Not below an owner's path. `import-diff` is offline only.
- Forks are not merged: disjoint blocks of two guests' file systems do not make one. RBD's format proves its base by name only.
- One host, loopback, no power loss, no Ceph cluster, no guest run. macOS and FreeBSD: type check only.

## For DF211
- **Taken:** section 16zy; commands `volume checkout|changes|export-diff|import-diff`; `changes` parameters `from_volume`, `exact`; discovery `volume_api.changes_from_volume`; note kind `rbd-diff`; files `.NAME.zeros3`, `.NAME.zeros3-new` beside disks.
- **Interfaces:** `Store.VolumeChangesFrom`, `Store.VolumeDiffImport`, `checkoutDisk(DiskCheckout)`, `volSource` (store or peer), `volMaps.differ` (maps read by digest, from afar), `volView.maps`. `imgRemote.changes` now goes through `volClient.changesFrom`.
- A capture or a view can name the generation to check out; pinning a consumer's base is a view of `volume:UUID@N`.
- **Not regenerated:** source map lines (srcmap.py has the row), producer sums (TestDF45 fails until then), test costs (ms in raw/tests.txt; Cuts takes 9 s, Checkout 4 s).
