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
