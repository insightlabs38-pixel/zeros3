# DF182: a scope's committed root costs what changed in it

Contributor slot 3 to DF183, which integrates and runs the gates. Pin research/next 7eb1be48 (DF176-DF179, engine 63c6aa21). MB = 10^6 bytes, kB = 10^3.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. "Atlas" is in no branch; DF89, 100, 104, 121, 144, 145, 150, 163, 170, 179 and the source were used.

## Which part of the metadata needed scopes (cost map, lab on the pin)
- **Not the journal.** Eight scopes in eight stores took 1.7 times the CPU of one store for the same 20000 commits, 1.1-1.2 times the time and a third more space, and share nothing: one journal lets commits share barriers.
  A busy scope of 500 keys beside 300000 quiet ones wrote 1.3 times what it writes alone and took as long. Group publication and captures need the one order; it stays.
- **The committed root of a scope.** A snapshot named every object in one JSON file: 8 MB for 30000 keys at each generation, whatever changed; each was read and counted on its own by marks, decoded whole for one lookup, and
  sent whole by `transfer`. A scope of 1.1 million objects could not have one at all (limit of 256 MiB; raw/million.txt). The older page experiment (`-snapshot-pages`) writes a file per page, under a key of the store.

## What was built (zeros3.go, section 16zk; ARCHITECTURE "Scope catalogs")
1. **A snapshot of 32 objects or more is a catalog**: a root of some 150 bytes over an ordered map in the CAS, from key to manifest, size, ETag and type. It uses the map code of file trees with nodes of 2 KB.
   Equal scopes have equal maps in any store, so `content` commits to a scope's state and `commitment` to its root.
2. **Snapshots from a log.** The store logs the keys set in a scope since its last catalog; the next one rewrites those paths. Without a log (restart, too many changes, base deleted) the map is made from all rows.
3. **Marks count leaves, not snapshots.** The manifests of a leaf count once, however many generations share it. A graph that follows a tier policy still counts by snapshot.
4. **`transfer -snapshot`** sends root, missing nodes, and manifests and chunks of new rows; the destination publishes the same root. One key is looked up along its path.
5. Bundles, archives, captures and older servers get the descriptor as before, byte for byte. What a catalog could not give back exactly stays one.

Writer per scope: the one server process; one snapshot at a time owns a scope's log. Several scopes at one moment are a capture (DF179). No consensus, failover or second writer: not built, not claimed.
Prior art: Merkle Search Trees (Auvolat and Taiani, SRDS 2019: one tree for a set of items, differences found from the root); Iceberg's specification (a table's state replaced by one swap, unchanged manifests reused);
FoundationDB partitions conflict checks and storage by key range, but keeps one sequencer for commit versions.

## Results (held out, code/HOLDOUT.md; raw/holdout1.txt, holdout2.txt; every snapshot compared with a model; medians, new / pin, the pin against itself in brackets)
| later generations | Node.js, 24000 files | Django, 6800 | **Linux 6.6, 82000** | CPython, 4500 |
|---|---|---|---|---|
| snapshot: written, MB | 0.65 / 7.2 (**0.09**) | 0.27 / 2.0 (0.13) | 1.2 / 23.3 (**0.05**) | 0.33 / 1.24 (0.26) |
| snapshot: CPU | 0.41 [1.04] | 0.69 [1.01] | **0.18** [1.00] | 1.05 [1.35], 7 ms |
| mark: CPU; graph memory | 0.38 [1.09]; 0.34 | 0.41 [0.95]; 0.34 | **0.30** [1.03]; 0.53 | 0.72 [1.03]; 0.43 |
| transfer: received, MB; time | 39 / 53; 0.29 | 1.7 / 5.5; 0.32 | **25 / 70; 0.15** | 25 / 27; 0.50 |
| one key of an old snapshot, p50 | 21 us / 20 ms | 15 us / 13 ms | **24 us / 69 ms** | 16 us / 3.4 ms |
| whole store at the end | 0.89 | 0.82 | 0.92 | 0.95 |
| first snapshot of a scope: CPU | 2.20 | 2.54 | 1.63 [1.14] | 1.49 |

**1.1 million objects** (synthetic, not held out): the first snapshot takes 2.8 s, the next, with 1100 changes, 0.09 s and 4.5 MB.

**Bounds missed.** Set 1: Django's later snapshots 0.69 (0.6) and first 2.54 (2.5); 509 directories as scopes 2.8 times the CPU (1.1). Set 2: CPython's later snapshots 1.05 (0.8), 0.26 of the bytes (0.25). PUTs before any
snapshot 1.06 for Node.js and Linux (1.03), where the only new code is one test of a map's length; later PUTs 0.91-1.05.
- The 2.8 times is mostly the file system: creating a file cost 0.35 ms or almost nothing in different processes. In one process, alternating (raw/pairs.txt, 1568 scopes, both orders), **CPU is 1.02 times and bytes 0.29** (0.36 with the namespace checkpoints that fell in); scopes from 32 objects
  alone 1.05, for one more durable write each. The second store costs up to 1.3 times the first even with equal forms, so read no more into these.
- Set 1 ran on engine 55d09df7, set 2 on de3e7c69 (whole maps made with less memory). The final engine also finds logs by prefix; a bucket had kept 64, and small scopes had pushed them out. On it ran the pairs, the million and a repeat of two CPython releases that agrees with set 2.

## Limits
- Changes scattered over the keys rewrite a 2 KB node each: 1% of 30000 keys, all scattered, is 0.8 MB against 8. Under 32 objects nothing changes.
- The first catalog makes builds before DF182 refuse the store; new stores write them, older ones with `ZEROS3_SNAPSHOT_CATALOGS=on` (raw/tests.txt, compatibility).
- `snapshot list` and `show` read roots only; damage to nodes is found by reads, `verify`, `gc` and the marks' turns. `open` read 1.25 times the CPU on Linux (0.12 s) [1.07], 0.86-1.10 elsewhere.
- Over 256 MiB of descriptor a scope can be stored, read, restored and sent as a catalog, but not be a bundle, an archive or part of a capture. Captures and imports still make the whole descriptor; an import reads the whole map to prove its counts. Logs are in memory: the first snapshot after a restart reads all rows. Cuts are at hooks, power loss was not tested.

## For DF183
- Taken: section 16zk, feature `snapcatalogs`, FORMAT field `snapshot_catalogs`, magics `ZSCR` and `ZSN1`, `root_transfer` kind `catalog`, queries `form=catalog`, `import=catalog`, `refs=ID`.
- For controlled transfer: `SnapshotImportCatalog(raw)`, `transferCatalog`; for reads: `snapshotLookup`, `snapRows`; `snapInner` gives the nodes of a base, so that a walk skips what two generations share.
- Changed elsewhere: file trees' map functions take an `ftMapKind`; `graphVolumes` runs before manifests are settled and takes `man`; the scan captures volume roots before it lists roots; `createSnapshot` replaces capture and publish; `snapshotForm` decides the stored form.
- **Source map and producer stamp are not regenerated; srcmap.py has no line for 16zk yet.** Seconds of the 11 new tests, neighbours, an existing flake of TestDF179GroupLifecycle: raw/tests.txt.
