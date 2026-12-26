# DF197: file trees changed and synced on a running server, with special files and extended attributes

Contributor slot 2 to DF199, which integrates and runs the gates. Pin research/next 4493ff8d (DF192-DF195, engine e687561e). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. "Atlas" is in no branch; DF140, 148-151, 160-163, 175-179, 184, 191 and the source were used.

## What was missing (cost map on the pin)
- **Trees could be written only with the server stopped**, or through a mount on the server's own host. Volumes, streams, captures and build caches are all online. A client that backs up a directory had to stop
  the server or keep objects: no links, modes, times, deletions or atomic states, and every sync asks for every key.
- **Trees lost metadata without saying so.** Extended attributes were dropped, so `ping` came back without its capability and directories without their ACLs; devices and FIFOs were refused.
- Considered and not taken: a flush log for tree `fsync` and faster sequential volume writes. Both only save time; these two gaps kept trees from being used for what they are for.

## What was built (zeros3.go: 16zs; 16za, 16zb, 15m, 15n)
1. **`/_zeros3/v1/tree/`** and `zeros3 tree ... -endpoint` for every command. `apply` takes a batch of the writer's own operations and makes one generation or changes nothing. Content goes ahead as chunks; the batch names
   them, and each is looked up and pinned before anything changes. `expect` fences; without it, batches of several clients follow each other.
2. **Directory syncs.** The client reads the head's map by digest, keeps its nodes in a file, and runs the offline comparison on that copy; what it does there is the batch. A lost answer, a faster client, a vanished file or a chunk
   collected meanwhile starts it again without a second read of files. An import computes the server's map itself, so it is not fetched back.
3. **`put`** and `chunks` in batches, offline too: a file's ranges mapped onto stored chunks; what is equal stays.
4. **Devices, FIFOs, sockets, extended attributes** (ACLs and capabilities among them) in sync, export, restore, tar, archives and their Python reader, bundles, transfer and mounts. Root version 3 and store feature `treemeta`, only for
   trees that have one; others are byte for byte as before and the pin's build reads them (raw/fence.txt).
5. Exports set the times of symbolic links. **A defect since DF151 is fixed**: files with holes and a time before 1970 were up to two seconds off in tar streams.

## Held out (code/HOLDOUT.md, committed at a371bd0e before the data was fetched; medians of 3 interleaved rounds; raw/holdout.txt)
`later`: sum over the states after the first. Every one of the 10 generations equals its source in names, bytes, links, modes, owners, times, devices and attributes.

| | later: wall s | client CPU s | wire MB | nothing changed: s | restore s | store MB as left / after `repack` |
|---|---|---|---|---|---|---|
| **ansible, 5 releases (25 000 files)**: tree (A / B) | **1.77 / 1.79** | **1.96** | 200 | **0.20** | **0.86** | 395 / **52** |
| restic 0.20 to the same server's S3 | 6.21 | 11.15 | **56** | 1.26 | 2.07 | **109** / 109 |
| pin, server stopped | 1.41 | 1.76 | - | 0.15 | 0.67 | 395 / 51 |
| pin, `sync` as objects | 10.25 | 3.73 | 304 | 2.57 | - | 492 / 123 |
| rsync `--link-dest` | 6.02 | 1.09 | 74 | 1.44 | - | 546 |
| **opencv, 3 releases (large binaries)**: tree | **0.34 / 0.35** | **0.55** | 165 | 0.01 | 0.25 | 306 / **76** |
| restic; rsync | 2.42; 1.43 | 4.19; 1.06 | **71**; 179 | 0.70; 0.14 | 0.91; - | 120 / 120; 337 |
| **Ubuntu system, 2 states**: tree | **0.16 / 0.16** | **0.18** | 26 | 0.06 | 0.38 | 150 / **73** |
| restic; rsync | 1.11; 0.44 | 1.54; 0.06 | **15**; 26 | 0.84; 0.42 | 1.12; - | 84 / 84; 173 |

At 100 Mbit/s, one round (tree with `-wire-link-mbit 100`): ansible 4.94 s and 48.6 MB, restic 10.38 and 55.8, rsync `-z` 6.66 and **16.8**; opencv 6.01 and 72.8, restic 7.91 and 70.7.

**Expectations.** Met: exactness, all wall times, nothing changed, settled stores, client CPU on loopback. **Missed:** wire bytes on loopback (1.7 to 3.6 times restic's: chunks go raw unless a link rate is given), at 100 Mbit/s by 3% for
opencv, and there its CPU too (0.87 of restic's, not 0.6). About 0.7 to 1.2 s of each restic command is its start. The pin's offline tree of the system differs from it in 538 of 6209 paths: 525 times of links, 9 special files, 4 with attributes.

210 200 files (development): unchanged 1.3 s, one file changed 1.4 s with a batch of 231 bytes; the map kept by the client is 108 MB, since it holds the small files.

## Costs and limits
- **A store grows raw until it is repacked:** 395 MB instead of restic's 109 before `repack`. With a link rate it is 111, and 61 after a repack instead of 52 (DF175's trade).
- The server applies a batch on one core, about 23 us an operation, and that tree has no other writer meanwhile. One generation takes about a million changed files. The client holds the whole map in memory.
- An edit from the command line makes files of the server's user unless owners are given. A tree mounted for writing is refused. Nothing of this is served below an owner's address. `checkpoint save` still needs the store itself.
- A symbolic link or special file with several names becomes several. ACLs are kept but not shown in mounts. In a writable mount attributes need `-xattrs` until the tree has one, because the kernel then asks before each write.
- rsync sends less for changed text files, since it finds differences inside a file; chunks are 64 KiB.
- SIGKILL and one virtual disk only; no power loss, no second host. Three real data sets, one of them synthetic in part (an ACL, an attribute and a FIFO were added).

## Proof
- `code/oracle.py`, an independent client from the protocol text (Python, own signing and byte model): 11 runs of 8 seeds, 57 021 batches, 629 SIGKILLs, with gc and repack beside six of them (three on the final engine); each batch whole or absent, 8126 whole generations compared (raw/oracle.txt).
- 14 tests and a fuzz target; 24 planted defects, all caught, five only after the tests were made stronger (raw/defects.txt). One of those stronger tests found a real one: mending torn chunks brought old bytes back over newer ones.
- Focused selection in both storage modes, race, fuzz: raw/tests.txt. **No gate was run, by assignment.**

## For DF199
- **Taken:** section 16zs, `/_zeros3/v1/tree/`, discovery `tree_api`, `tree` flags `-endpoint -workers -wire-link-mbit -map-cache -update -delete -no-xattrs`, command `tree xattrs`, `mount -xattrs`, store feature **`treemeta`**, file tree
  root version 3, map rows of kind 4, inode types 4 to 7, archive feature `treemeta`. DF196's section of object versions is also called 16zs.
- **Seams:** `FileTree.Apply`, `FileTreeFile.MapChunks`, `Store.FileTreeApply(tree, options, each)`; `ftSync.note` records a sync. `punch` is now `clear`. A reader of tree rows must know kind 4 and the new types (`ftTypes`); `FileTreeInfo.special()`.
- Known features are listed in two places (`ftMetaFeature` beside `ftWeaveFeature`). Two older expectations changed with the behavior: a FIFO is taken (DF150), and only an unknown type is refused by a mount (DF161).
