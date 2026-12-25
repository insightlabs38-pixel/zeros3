# DF176: disk images as exact histories

Contributor slot 1; DF179 integrates, qualifies and publishes. Pin research/next 6aa24f04 (engine f08b0fa8). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5; independent tools qemu-img/qemu-io 8.2.2, zlib 1.3. "Atlas" C/E2/G2 is in no branch; F55 there is not about images. DF140, 148, 149, 160, 163 and the current source were used.

**Outcome.** `zeros3 image` takes qcow2 chains and raw images into a volume, one generation per state (backing files, internal snapshots, active state), reads only what the format does not
prove unchanged, records how consistent somebody *declared* a state, and can keep the image file byte for byte at almost no cost beside its states. No qemu is needed.

## What was missing (cost map on the pin)
- An image history could enter only flattened, the whole disk per state (`qemu-img convert` through NBD), and nothing said which generation was what.
- An uncompressed qcow2 imported as a volume beside its disk adds 0 MB: extents already share. **So no format-aware splicing was built for that.** Two cases did not share: compressed images (stored twice), and
  images whose 64 KiB clusters repeat older blocks (156 MB for five states of a SQLite disk).
- qemu compresses clusters with fixed zlib parameters. Every sampled cluster of Debian and CirrOS images was what zlib 1.3 makes of its content.

## What was built (zeros3.go: 16zg; 16z, 16z2)
1. **Notes**: a JSON object of up to 2 KiB in a generation's root, part of its commitment, carried by bundles, archives, transfers and forks. Root version 3, feature `volnotes`; volumes without notes are written as before.
2. **`VolumeChanges`** (ranges two generations map differently, reading no content) and **`Clone`** (maps ranges of any generation into a volume), in Go and over HTTP; `write?vector=1` for many small edits.
3. **Capture.** States are identified by tables, and by size and time where a file is written in place. The base is the newest generation the image still has; what anybody did to the volume since is found and undone. Equal 4 KiB blocks of changed clusters are not sent.
4. **Originals**: a self-contained volume with the file, mostly cloned from the states. Clusters that a Go copy of zlib's matcher rebuilds exactly are left out; the file's tables say where their content lies. SHA-256 proves each restore.
5. **Restore**: raw, qcow2, a qcow2 overlay with only the changes over a (checked) base, or the original file.

## Held out (code/HOLDOUT.md, committed at 04992362 before the data was fetched; raw/published.jsonl, raw/histories.txt)
Settled store (after `repack -apply`), MB; all files and states exact, `verify -deep` clean:

| published images | states and originals | pin: states and files | pin: states only | pin: files only | clusters rebuilt |
|---|---|---|---|---|---|
| Ubuntu 24.04 minimal, 2 releases | **273** | 662 | 277 | 445 | 15 864 of 15 864 |
| CirrOS 0.5.2, 0.6.2 | **39.5** | 56.2 | 39.0 | 36.8 | 270 of 270 |
| Fedora Cloud 44 (another compressor) | 1021 | 1028 | 514 | 568 | **1** |

Sums over the later states, medians of 3 rounds, server on loopback; `nbd` is the pin with `qemu-img convert` into the same volume:

| | wall s: image / nbd | wire MB | client + server CPU s | stored MB, settled |
|---|---|---|---|---|
| pandas 2.2.0-3 on ext4 (64 MB of blocks changed) | **0.61** / 1.79 | **64** / 146 | **1.44** / 3.39 | 24.1 / 23.6 |
| SQLite, scattered (35 MB changed) | **0.50** / 1.14 | **36** / 134 | **1.04** / 2.43 | **36.2** / 46.1 |

First captures and whole restores: level with `nbd` or up to 19% faster (SQLite's restore 5% slower). Syncing raw images as objects took 20.5 s for pandas; overlay files as objects 1.5 s, but reading a state then needs the whole chain.
**Expectations.** Met: all clusters of Ubuntu and CirrOS, store ratios (0.99 of states only, 0.41 of both), wall under half, SQLite's bytes. **Missed:** pandas sent 0.44 of `nbd`'s bytes, not a third, and a trusted delta took as long as a whole
restore (0.17 s), since each release rewrites half of that disk.

**After the held-out runs** (raw/posthoc.txt): the frozen engine asked for extents once per changed range, so SQLite's trusted delta took 0.85 s; now 0.17 (development data). An image of a foreign compressor is given up
after 512 clusters: Fedora's capture 30 to 12 CPU-s, 0 clusters rebuilt.

## Costs and limits
- **Rebuilding costs a compression**: 25-29 CPU-s to capture an Ubuntu image with its original (570 MB allocated; 3.4 for the state alone on the pin), 20 to restore the file. The Go encoder makes 32 MB/s per core, C zlib 30.
- zlib-ng (Fedora) and zstd clusters are kept as they are. Compressed images are sent to a server decoded (Debian: 1.1 GB for a 348 MB file).
- What two captures share rests on the format's rules and on file size and time; `-verify` reads everything. The active state of a file that is still written is no base for the next capture.
- Consistency is a declaration: nothing is checked or derived. Memory states of snapshots are only in the original. Images in use are refused by qemu's locks.
- Through a server a failed capture leaves a head without a note: not a state, completed by the next capture (tested at every write).
- Refused: encryption, external data files, extended L2, VHD/VHDX/VMDK, devices. One host, loopback; no power loss, no guest was run. Histories are real file contents, but the writes were made by debugfs and qemu-io.

## Evidence
raw/tests.txt (cases, modes, times, version fence), raw/defects.txt (21 planted defects, all caught; three only after tests were added), code/fixtures.sh (small qemu images in testdata/df176). Bugs found by the tests: paging of changes over a resize; an all-zero cluster cloned as a hole; the unpadded last snapshot entry of real qemu files.

## For DF177, DF178 and DF179
- **DF177:** `VolumeChanges(vol, from, gen, off, limit)`, `GET changes`; notes have names and times of states. **DF178:** `VolumeWriter.CommitNote`, `VolumeSession.PublishNote`, `publish?volume=&note=1` label a disk in use; a note is any JSON object, ours has `"kind"`.
- **DF179:** a captured state is a generation whose note has `kind` `disk-image`, with `consistency` and `declared_by`; `ImageNote` is the schema. No group of volumes is atomic here.
- **Taken:** section 16zg, command `image`, feature `volnotes`, volume root version 3, `GET changes`, `POST clone`, `write?vector=1`, `publish?note=1`, `volume_api` fields `max_note_bytes`, `max_write_parts`, `changes`; magics none.
- Regenerate the source map (row added to srcmap.py) and the producer stamp. `infState` has a new field `end`; feature lists gained `volnotes` in two places.
