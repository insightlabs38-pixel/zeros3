# DF199: `compose` into every kind of root

Baseline research/next 4493ff8d (DF192-DF195, engine e687561e). Integrator of DF196-DF199 (integration and gates: last sections). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. "Atlas" is in no branch; DF121, 148, 150, 151, 158, 162, 163, 172, 178, 179, 187, 191, 195 and the current source were used; perf-book was not consulted.

## What was missing (cost map on the pin)
- `compose` (DF163) makes objects out of ranges of any root. **Nothing led the other way**: a tree file, a directory or a part of a volume out of what other roots hold took a client that downloads and writes
  it again, or a stopped server. DF163's own table says "no" there.
- The strongest way online, a snapshot exported as a directory, imported into a store of the client and transferred as a generation, moves the content twice for bytes that the server never lacked.
- Compared and not taken: a tree directory as many objects (flat ETag and SHA-256 force a full read; `compose` does single files); one writable alias for several roots (they would no longer be independent);
  online writing of trees in general, begun here and left to DF197, whose claim was two minutes older.

## What was built (zeros3.go, section 16zu; PROTOCOL "Into a file tree or a volume")
1. **`compose` with `into`** (compose_version 3; CLI destinations `tree:UUID/PATH`, `volume:UUID#OFFSET`, `new`): one generation of a tree or volume out of ranges of objects, versions, snapshots, volumes, trees, literals and zeros.
2. **Directories**: everything below a bucket's prefix, a snapshot's or a tree's directory as a directory, with links and attributes; keys become paths as `snapshot export` makes them.
3. **By reference.** Chunks are named again, not read or stored, where a range covers 16 KiB of one (tree) or whole blocks (volume). Results depend on no source.
4. The same in batches of a tree: operation `compose`, and `ranges` of `write` and `append`.

Nothing on disk is new. Sources are resolved once and held; `expect` keeps a repeated request from being applied twice.

## Held-out results (code/HOLDOUT.md, fixed before the data was fetched; raw/held.jsonl; medians of three; every result read by the pin's engine and compared)

| | ansible-core: 5766 files, 15.9 MB | pyarrow: 750 files, 192.6 MB |
|---|---|---|
| **prefix to tree: compose** | **119 ms**, 4.5 KB moved | **27 ms**, 4.5 KB |
| exported, imported, transferred (online) | 562 ms, 35.7 MB | 1094 ms, 197 MB |
| the same with the server stopped | 487 ms, 30.5 MB; stopped 210 ms | 895 ms, 195 MB; stopped 463 ms |
| store grows: compose / import | 2.5 / 3.2 MB | 0.4 / 1.3 MB |
| **image object to volume: compose** | **98 ms**, 4.6 KB | **349 ms**, 4.5 KB |
| download and volume API (online) | 347 ms, 181 MB | 1264 ms, 713 MB |
| `volume import-object`, server stopped | 147 ms | 366 ms |
| store grows: compose / import-object / written | 0.8 / 0.8 / 21 MB | 9.4 / 9.4 / 184 MB |

All four expectations are met. Of small text files the part up to 2 KiB is copied into the tree's map, which is most of what a tree of them costs.

## Limits
- One host, loopback; cuts at hooks, no kill of processes, no power loss.
- A range of 16 KiB keeps its whole chunk, up to 256 KiB. Files of a volume in 4 KiB extents are copied.
- A tar stream goes into objects only. A volume does not grow for a composition. A mount or NBD client that has the root open for writing refuses it.
- Tests: raw/tests.txt. Planted defects: raw/defects.txt.

## Integration of DF196, DF197 and DF198
All three were READY on the common pin with released leases: a47b3b17, 21404851, 36d85e08. Each keeps its own report, all are merged. Every line a branch added was looked for in the result; what is missing was reconciled as below.
- **Allocations.** Two branches had taken section 16zs: DF196 16zs, DF198 16zt, DF199 16zu, **DF197 now 16zv**. Store features: DF196 `objectversions`, DF197 `treemeta` (tree root version 3); DF198 and DF199 none. Discovery: `tree_api`, `images`, compose 3.
- **Trees (DF197) and copies.** A directory taken from a tree would have failed on its devices and FIFOs and lost extended attributes; it now has both, and a file that is replaced has the attributes of its new source only. DF197's batches carry `compose`,
  `ranges` and `from`; their refusals got the codes of `compose` instead of 500. Generations that a batch has read are let go before `keep` deletes. A composition does not wait for a mount that stays.
- **Versions (DF196).** An S3 version ID names a source. A delete marker is no source; it would have made an empty file.
- **Images (DF198).** A layer in a registry's tree is a file: it goes into a volume, an object or another tree without its bytes being moved.
- DF197's test of DF178's listing got the argument that DF196 added to it.

`TestDF199GroupLifecycle`: a batch over the wire makes a tree out of an old version, a layer and literals, with a FIFO and attributes; it is copied, a layer becomes a volume and an object version; versions and image are deleted and collected, the trees
move to a second store. Every byte and attribute is compared, `verify -deep` passes on both.

| | object | volume | tree |
|---|---|---|---|
| from object, S3 version, snapshot, volume, tree file, image layer | `compose` | `compose` | `compose`, batches |
| from everything below a prefix or directory | tar only | no | `compose` |

Not supported: a bucket's versioning setting in scope archives, replicas and detached owners (the IDs travel; set it again there); transactions in such buckets; DF197's routes and the registry below an owner's path (`compose` works there).
On the integrated engine the held-out set gave the same result in one round (raw/held_integrated.jsonl): 131 and 29 ms for the trees; pyarrow's volume took 398 ms, `import-object` with the server stopped 380.

## Gates (raw/gate.txt): both clean
Commit 98186756, engine 70e64a20; the commit after it holds only this report. Each gate was started once.
- `scripts/validate.sh fast`: exit 0, 270 s; 3039 selected, 2747 pass, 292 skip, 0 failing.
- **`scripts/validate.sh authority`: exit 0, 1288 s**; 3461 selected, 3179 pass, 282 skip; natively 125 selected, 114 pass, 11 skip; 0 failing, 0 unexpected skips.
- 305 of 3586 tests have no recorded cost (8.5%, limit 10%). Not run: race lanes beyond the named tests, root-qualify, qualify.
