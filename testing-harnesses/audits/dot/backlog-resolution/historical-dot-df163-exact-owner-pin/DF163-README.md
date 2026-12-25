# DF163: objects composed from what the store has, generations moved by what is missing

Baseline research/next a09ef74d (DF156-DF159, engine 6e979bc3). Integrator of DF160-DF163 (integration and gates: last sections). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. "Atlas" R2/R10/F2/P8 is in no branch; DF106, 119, 121, 140, 143-159 and the current source were used.

## What was missing (cost map)
- Joining or editing objects needed S3 multipart: parts of 5 MiB at least, so small objects could only be downloaded and put again. `CopyObject` takes whole objects only.
- Content crossed between kinds of roots only as a whole volume (`export-object`), or offline. A tree or snapshot became a tar object through the client.
- A volume or tree reached another store as a bundle: against the receiver's head at best, blind to what it had for another reason, and only while it was stopped.

## What was built (zeros3.go, section 16zd of this branch)
1. **`compose`** (`POST /_zeros3/v1/compose`, CLI, Go `Store.Compose`): one object out of byte ranges of objects, retained versions, snapshot entries, volume
   generations and tree files, with literal bytes and zeros between them; or out of a snapshot's or tree's tar stream. Sources are resolved once and held;
   conditions on source, result and destination; operation IDs. **The result is the object that a PUT of the same bytes makes**: chunks, SHA-256, ETag. It
   records no recipe and depends on no source. A chunk that is a whole chunk of a source is taken by its proven digest.
2. **`transfer`** (`/_zeros3/v1/root`): a volume or tree generation between running servers. The destination walks the root as far as it holds the nodes, names what
   it lacks, and publishes once nothing is missing. Content that it holds only inside an object's optimized body it makes itself.
3. One lock step for all imports of typed roots (it was written out twice).
4. **Defect found by the lab, fixed:** a compressed native stream was staged by its size on the wire, so content that compresses well failed with 500. It hit
   `replicate -wire-link-mbit` too.

No store format, feature or object format changed; the pin's engine reads what this one writes (raw/compat.txt).

## Results (held out: code/HOLDOUT.md; three rounds, medians; every result compared by SHA-256; all rows in raw/holdout.md)

| scikit-learn 1.6.1, 21 MB | wall ms, 0 / 20 ms round trip | sent and received, MB | server CPU ms |
|---|---|---|---|
| 1418 files as one tar: download and PUT | 260 / 2219 | 45.6 | 270 |
| compose | **103 / 177** | **1.6** | 170 |
| tar edited in two places: download and PUT | 81 / 114 | 42.3 | 120 |
| S3 multipart copy | 84 / 185 | 13.7 | 160 |
| `sync` by a client that has the edited file | 102 / 214 | 0.42 | 90 |
| compose | **42 / 83** | **0.14** | 100 |
| tree generation to a tar object: export and PUT | 154 / 188 | 45.5 | 170 |
| compose | **77 / 114** | **0.003** | 170 |

| scikit-learn tree, 21.7 MB, to a server that has | transfer: ms, MB | with `-wire-link-mbit 100` | bundle: ms, MB (server stopped for the import) |
|---|---|---|---|
| nothing | 107, 21.7 | 238, 9.4 | 351, **7.9** |
| the release before | 53, 4.0 | 112, 1.4 | 93, **1.1** |
| the same files as objects | **19, 0.41** | 24, 0.40 | 361, 7.9 |

- grpcio wheels and ext4 volumes behave alike: compose half the time of a download, volumes against the release before 5.3 MB raw, 1.8 compressed, 5.1 as a bundle.
- Taking proven digests saves 15% of the CPU of a composed copy and no time: MD5 on one core sets that, about 620 MB/s (raw/reuse.txt).
- Stored bytes are those of the PUT. **A tar of small files shares almost nothing** (21.05 of 22.5 MB stored again), nor does a volume (blocks): composing saves the transfer there, not space.

**Expectations.** Met: bytes (1), the client with a local copy (2), 1.9% of the tree sent to a server with the objects (3), bundles smaller where nothing is held (4: by 57-64%).
**Missed: at 20 ms, compose was to take under half of a download everywhere; for one large object it takes 61-73%**, since the relay delays but does not limit bandwidth.
In the first runs the lab's multipart arm had parts under 5 MiB; the lab was changed and those runs repeated, the engine was not.

## Limits
- Objects are the only result: no volume or tree out of ranges. The server reads and hashes everything it composes.
- `transfer` needs both servers online and the destination's head to be a generation the source still has. It has no resume record: a rerun negotiates again.
  It sends chunks as they are; use a bundle or archive (DF158) for a server that has nothing.
- A snapshot's tar holds the time of its export, so two are not equal. One host, loopback; crash cases are cuts at hooks.

- Checks of this part: raw/tests.txt, raw/defects.txt (planted defects), raw/rounds.txt (what cut answers cost).

## Integration of DF160, DF161 and DF162
All three were READY on the common pin with released leases; merged heads 55ca3522, d2efdb8c and fe00edd2. Each keeps its own report; nothing was dropped.
Sections: 16z3 disks (DF160), 16zb mounts (DF161), 16zc woven extents and checkpoints (DF162, was 16zb), 16zd this part. A checkpoint group is one generation of a tree, so `transfer`,
bundles and archives carry it whole. What merged as text and was wrong, each found by zeros3_df163_group_test.go, which fails without it:
- **DF161's commit did not record DF162's feature.** It publishes through a new shared barrier, past the function that raised `treeweave`: a store with woven extents would not have
  said so, and an older engine would have opened it.
- **DF161's `copy_file_range` did not trim woven extents**: copying a part of a checkpoint file in a mount wrote a row that no reader accepts.
- In `serve`, a mount that cannot be made now also takes down the NBD socket. DF161 had no row in the source map and `mount` was missing in the command list.

The fixture: a disk in use over NBD, a checkpoint in two layouts, the group mounted for writing; generations sent to a second server meanwhile; an object composed from all three; the
first store deleted; the second gives every byte back through the tree, checkpoint and block readers. code/together.sh does the same with real processes and a kernel mount (raw/together.txt):
the second layout of a 3.84 MB checkpoint took 9470 bytes to store and to send. raw/integration.md: the results above on the combined engine.

| supported | object | volume | tree, checkpoint group | snapshot |
|---|---|---|---|---|
| source of `compose` | yes | generation | file; whole as tar | entry; whole as tar |
| between running servers | `replicate` | `transfer` | `transfer` | `snapshot`/`replicate`, bundle |
| result of `compose` | yes | **no** | **no** | no |

## Gates (raw/gate.txt)
Commit 9f1ee3c4, engine 24ce0cc2; the commit after it holds only this report. Each gate was started once, one after the other.
- `scripts/validate.sh fast`: exit 0, 258 s; 2806 selected, 2514 pass, 292 skip, 0 failing.
- **`scripts/validate.sh authority`: exit 0, 1082 s**; 3117 selected, 2835 pass, 282 skip, and natively 125 selected, 114 pass, 11 skip; 0 failing, 0 unexpected skips. A clean run.
- Measured costs of the group's 44 new names were added, nothing else changed there: 305 of 3242 (9.4%) have none; the limit is 10%.
- Not run: race lanes beyond the named tests, root-qualify, qualify.
