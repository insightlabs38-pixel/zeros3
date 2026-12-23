# DF145: paged chunk lists

A manifest repeated all chunk rows of its object, 36 bytes each, in every root. Now a long list is an immutable tree of row
nodes in the ordinary CAS, and the root record holds its digest, the last few rows, and the SHA-256 and MD5 states after the
object's last whole 64-byte block. A small append writes one root of 1 to 2 KB at any length, and the first append after a
restart, or to a copy, no longer reads the object. Engine: `zeros3.go` section 5a. Formats: docs/ARCHITECTURE.md, "Paged chunk lists".

Nodes end where a digest says so (as content-defined chunks do), so the tree depends only on its rows: appending gives the
tree a fresh build gives, and versions and copies share nodes. There is one representation above the threshold and the old
flat record, byte for byte, below it: 512 chunks, or 64 final chunks for an appended object. Readers, history, snapshots,
copies, multipart, bundles, repair, tiers, authority and GC keep their semantics.

**Why this structure.** Priced on real lists first (`code/design.go.txt`, `raw/design-dev.txt`), bytes per 1,000-byte append at
512 MiB: flat 115,890; segmented list 4,415; delta chains 4,988 to 15,360, and they hurt cold reads; any tree with a short
inline tail about 945. Trees differ in edits: a mid-file insertion costs 58,446 with fixed pages, 5,862 with content-defined ones.

## Results

Pin against candidate, interleaved in rotating order with a second pin run (A/A). Holdout, fixed before fetching (`raw/holdout.md`):
GH Archive 2019 as the log, medians of 2 to 3 rounds; all numbers in `raw/holdout-results.md`, development runs in `raw/dev.md`.

| | pin (A/A) | paged |
|---|---|---|
| 1,000-byte append, bytes stored: 1 / 32 / 512 MiB | 4,271 / 11,197 / 119,672 (same) | 4,271 / **4,018** / **4,297** |
| same at 512 MiB: p50, CPU | 3.3 (3.9) ms, 2.6 (2.9) ms | **0.35 ms**, **0.19 ms** |
| first append after restart, 512 MiB | 1.57 (1.70) s, 546 MB read | **2.1 ms**, **40 KB** |
| same, 32 MiB | 126 (141) ms, 43 MB read | **1.4 ms**, 89 KB |
| cold 4 KB read, 512 MiB, p50 | 442 (476) us | **282 us** |
| warm 4 KB read, p50: 32 / 512 MiB | 9.5 (9.1) / 201 (214) us | 11.1 / 220 us |
| copy and append, 128 MiB (development log) | 370 ms, 61.8 KB | 1.5 ms, 3.6 KB |

Negative and neutral results:

- **Whole new versions of a file gain nothing.** scipy and Go source trees: stored bytes within 0.03% per version and between
  -0.5% and +0.1% after GC and repack. Their edits touch most nodes; the list is 0.04% of the data anyway.
- Tiny objects, small appends, 300 KB PUTs, 512 MiB PUTs and sequential reads: same bytes, times within or near the A/A spread.
- Warm random reads cost 1 to 2 us more (tree walk). The library call `HeadObject`, which returns the list, takes 15 to 60% longer
  cold; HTTP HEAD reads only the root.
- **Full mark scans use up to twice the CPU** when the metadata is already in memory (9 instead of 4.5 ms for 51 roots of 2,000
  rows), with equal elapsed time and 1/27 of the bytes read. An append plus delta mark: 2.5 instead of 1.6 ms CPU.

Limits:

- An append still reads the object once when no state is recorded: after a multipart upload, or after a restart or copy while the
  list is short. The holdout log has 165 KB chunks, so its 10 MB object (62 rows) stayed flat and was reread in 38 ms.
- Marks expand the whole list of each changed root, and an append in a store with authority bodies checks every chunk, as before.
- A bundle carries all nodes with each paged manifest. Bundle records stay limited to 64 MiB, lists over 2^24 rows stay flat.
- `stats` counts list nodes as chunks. Packs with live nodes are not offloaded, like packs with live manifests.
- Virtual machine, page cache not dropped ("cold" is the engine's caches). Crash cases are panics at hooks, not power loss.

Checks (`raw/tests.txt`): 15 new tests and 38 named neighbours, all in both storage modes, about 2 minutes; 5 under the race
detector; the decoder fuzzed for 25 s; 9 deliberate defects, each caught. The pin's binary opens a store before its first paged
manifest and refuses it after. No gate or broad suite was run.

## For DF147

- **Identity.** A root is still named by UUID and the SHA-256 of its record. `ZMF5` names a `ZCN1` tree, by digest, length, level, rows
  and bytes. `isPagedManifest` tells; `decodeBinaryManifest` and `unmarshalManifest` refuse it (`errPagedManifest`): whoever holds raw
  record bytes calls `wholeManifest` or `expandManifest`. `servedManifest.sums/ends` are only the rows after `base`: call `listView` or `listWhole`.
- **Liveness.** `reachManifest.nodes` are counted as chunks with their manifest, also when a body serves it; `rr.listNodes` lists them.
- **Persistent changes.** Feature `manifestpages`, `FORMAT.json` `manifest_pages`, records `ZMF5`, `ZCN1`, bundle image `ZMI5`,
  environment `ZEROS3_MANIFEST_PAGES=off|on`. The journal and its records are unchanged. Stores without the marker stay flat unless `on`.
- **Merging** (tried against the branches of 06:30Z). DF146, one place in `appendObject`: keep both blocks, in either order, before
  `publish`. DF147, `extendObject`: `appendKept` takes one argument and `appendStateOf` returns `sm` too; when `!present` call
  `listWhole(sm)` first; page after the last member, from the final `st.sha` and `st.md5`. DF144: join the feature and marker lists.
- Derived data is left to you: `TestDF45ProducerIdentity` fails here only because `rgProducerSource` is stale. In a disposable copy
  `ZEROS3_PRODUCER_UPDATE=1` changed that one constant and no producer sum; `go generate ./...` changes the header's source map.
- `df49Oracle` now counts list nodes and `df143Lab.check` compares the whole list. New tests need costs; times are in `raw/tests.txt`.
