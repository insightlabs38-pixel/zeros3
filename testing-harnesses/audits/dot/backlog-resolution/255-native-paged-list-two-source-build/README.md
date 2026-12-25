# Build native paged list nodes from two immutable row sources

**Accepted independent native DF147 patch**, owner 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de, source de6605d6d733d87d1abbf3f839be305e9b36b86d. Exact replay ceabcb3d632d382bae38da223d7d71e032d560fb. Not dependent on 251 or 253.

Treat the already validated existing right-edge rows and appended rows as one read-only sequence. Preserve the existing row order, node-cut rule, lengths, node SHA and returned component order. Copy only the final owned node records, instead of also allocating a joined row array at every tree level. Neither source row slice is modified. Keep the original node getter, validation and all persistence behavior.

The independent reference panel compares the old implementation, reuse-only-when-no-old-edge, and two-source forms on actual DF147 32 MiB CLDR/128 MiB ELF lists (212/1,628 rows and 6/24 native nodes). Larger controlled geometry repeats the measured metadata rows without claiming additional stored logical objects. All variants retain exactly equal refs and ordered serialized nodes. The final native panel adds 1/8/16/64-row fresh and extension controls, 8 further actual object appends, four independent concurrent native builders, complete source SHA via ordinary native serving and deep Verify. Compiled producer identity and focused race actual and small geometry lanes pass.

| Eight repeated builds | Stock / native median ms | Allocated bytes stock / native |
|---|---:|---:|
| CLDR actual 212-row extension | 0.146 / 0.134 | 178560 / 99200 |
| ELF actual 1,628-row extension | 0.814 / 1.379 | 1181568 / 638848 |
| CLDR 4,096-row extension | 1.801 / 1.162 | 2829696 / 1551744 |
| ELF 4,096-row extension | 2.710 / 1.441 | 2756224 / 1478272 |
| CLDR 65,536-row extension | 44.169 / 33.838 | 44193280 / 24727224 |
| ELF 65,536-row extension | 52.000 / 27.568 | 42456832 / 23122176 |

Allocation savings persist at 1–262,144 rows; large geometry approximately 44–46%. Small timing is mixed and host-variable, including slower actual ELF extension and noisy 16-row trials. The initial independent actual ELF extension was 0.750 / 0.649 ms, so do not claim a reliable small-append wall improvement. The strongest evidence is removal of the entire intermediate join and consistent allocation reduction, with all format bytes identical. Large controlled geometry is not end-to-end storage or device performance.

Reproduce Go 1.27 against exact owner plus native.patch. Set ZEROS3_BACKLOG_251_ROOT. TestBacklogList255Construction and TestDF45ProducerIdentity normal, with ZEROS3_BACKLOG_255_FOCUSED=1 for the race panel (real and 1/8/16/64/4,096-row controls; all large controlled cases in normal). Reference code and raw reference data are supplementary.


## Independent native patch

```diff
--- a/zeros3.go
+++ b/zeros3.go
@@ -108,63 +108,63 @@
 //    20547    Unified publication units: one-barrier commit groups, journal redo (DF56)
 //    21321    Manifests (immutable, JSON)
 //    22273    Paged chunk lists: content-defined trees of list nodes, digest resume (DF145)
-//    23846    Visibility journal (append-only, checksummed)
-//    26443    Store: format, namespace, and object CRUD
-//    27364    Compact namespace generations: paged tables, sorted overlays, consolidation (B3)
-//    30274    Sealed journal history: compressed segments behind the durable log (DF40)
-//    31811    Folded journal history: runs of what a range still means (DF144)
-//    35891    Version history/restore, history pruning, ListObjectsV2
-//    36718    SigV4 authentication (header and presigned-URL)
-//    37993    Request payload checksums and S3-shaped XML error/response types
-//    38718    HTTP routing and S3 operation handlers
-//    39602    Conditional operations (PUT/GET/HEAD preconditions)
-//    39822    Append to an object: write offset, retry identity, native path, lanes (DF143, DF147)
-//    40983    Durable operation receipts (DF146)
-//    43186    CopyObject
-//    43499    Multipart upload
-//    45515    Stats and reachability scanning
-//    50334    Verify
-//    51216    Store locking and safe offline GC
-//    51564    Offline compaction (`zeros3 compact`)
-//    53339    Pack reclamation and repacking (`zeros3 repack`)
-//    55703    Reconstruction-ordered pack layout: co-access probes, anchors, estimator (B5)
-//    56163    Online maintenance: epochs, pins, live GC and repack (B4)
-//    60819    Optimization scheduling: dirty families, bounded slices (DF27)
-//    61478    Physical tiers: status and pack movement (`zeros3 tier`)
-//    62390    Content-aware tier policy and rebalance (`zeros3 tier policy|rebalance`)
-//    63654    Remote pack bodies: index stubs, read indexes, ranged-GET and disk page caches, offload/recall/collect (`zeros3 remote`)
-//    68124    Managed remote repository: registry, protected backup roots, owner fence, backup create/verify/release/restore (DF38)
-//    71443    Planned store handoff: seal, verified move, one-way commit (`zeros3 handoff`, DF142)
-//    72648    Streaming object reads (full and ranged GET), verified chunk cache, pipelining
-//    73648    Delta sync client, credentials, and parallel transfer
-//    78463    Bulk logical-chunk transport (v2)
-//    79404    Recursive directory sync
-//    80369    Remote replication (`zeros3 replicate`)
-//    81751    Peer-assisted corruption repair (`zeros3 repair`)
-//    82737    Namespace (prefix/bucket) replication
-//    85668    Copy-on-write namespace fork (`zeros3 fork`)
-//    85876    Snapshots and restore
-//    88555    Structural diff and inspect (introspection)
-//    89123    Pinned file view of a snapshot: ranged reads and directory export (F46, DF140)
-//    91760    Portable snapshot bundles (`zeros3 bundle`)
-//    93699    Delta (thin) snapshot bundles (`zeros3 bundle export -base-snapshot`)
-//    94579    Structured representations: optional tar/SQLite/CAR/Merkle storage (Z3-I0)
-//   114667    Representation-authoritative bodies: pin/representation/delta, closure, revert (Z4-C1)
-//   128773    Global representation-graph optimization: closure cost, search, transitions (B6)
-//   137359    Joint edit histories: one block of edits for a family, composed on read (DF138)
-//   138456    Region-aware similarity discovery: positional fingerprints, posting index, complementary bases (B7)
-//   139595    Cross-format canonical streams: body references, ZIP replay, canonical graph nodes (B8)
-//   141032    Grouped authority records: group log, tombs, seal indexes, compaction (B9)
-//   142269    Reversible executable normalization: ELF/PE parse, Go units, x86 slots, kind 15 (B9)
-//   143724    Verified decoded-window cache (B9)
-//   146497    Deep canonical streams: nested containers, page and block splices, kind 16 (B10)
-//   147842    Windowed and estimated similarity deltas (extracted dcore)
-//   150522    ZN7 model container and ggml quantizers (extracted numcore/qcore) and ZN7 authoritative bodies
-//   158709    Exact Brotli and LZ4 replay (extracted brotliz3/lz4z3): Parquet pages and SST blocks of the hard codecs
-//   164981    Pack protection sets: Reed-Solomon columns, domains, repair (`zeros3 protect`, DF141)
-//   167202    Sparse volumes: typed generation roots, map tree, overlay runs, volume bundles (DF140)
-//   170868    CLI dispatch, HTTP server/startup, and main
-//   191554    Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)
+//    23855    Visibility journal (append-only, checksummed)
+//    26452    Store: format, namespace, and object CRUD
+//    27373    Compact namespace generations: paged tables, sorted overlays, consolidation (B3)
+//    30283    Sealed journal history: compressed segments behind the durable log (DF40)
+//    31820    Folded journal history: runs of what a range still means (DF144)
+//    35900    Version history/restore, history pruning, ListObjectsV2
+//    36727    SigV4 authentication (header and presigned-URL)
+//    38002    Request payload checksums and S3-shaped XML error/response types
+//    38727    HTTP routing and S3 operation handlers
+//    39611    Conditional operations (PUT/GET/HEAD preconditions)
+//    39831    Append to an object: write offset, retry identity, native path, lanes (DF143, DF147)
+//    40992    Durable operation receipts (DF146)
+//    43195    CopyObject
+//    43508    Multipart upload
+//    45524    Stats and reachability scanning
+//    50343    Verify
+//    51225    Store locking and safe offline GC
+//    51573    Offline compaction (`zeros3 compact`)
+//    53348    Pack reclamation and repacking (`zeros3 repack`)
+//    55712    Reconstruction-ordered pack layout: co-access probes, anchors, estimator (B5)
+//    56172    Online maintenance: epochs, pins, live GC and repack (B4)
+//    60828    Optimization scheduling: dirty families, bounded slices (DF27)
+//    61487    Physical tiers: status and pack movement (`zeros3 tier`)
+//    62399    Content-aware tier policy and rebalance (`zeros3 tier policy|rebalance`)
+//    63663    Remote pack bodies: index stubs, read indexes, ranged-GET and disk page caches, offload/recall/collect (`zeros3 remote`)
+//    68133    Managed remote repository: registry, protected backup roots, owner fence, backup create/verify/release/restore (DF38)
+//    71452    Planned store handoff: seal, verified move, one-way commit (`zeros3 handoff`, DF142)
+//    72657    Streaming object reads (full and ranged GET), verified chunk cache, pipelining
+//    73657    Delta sync client, credentials, and parallel transfer
+//    78472    Bulk logical-chunk transport (v2)
+//    79413    Recursive directory sync
+//    80378    Remote replication (`zeros3 replicate`)
+//    81760    Peer-assisted corruption repair (`zeros3 repair`)
+//    82746    Namespace (prefix/bucket) replication
+//    85677    Copy-on-write namespace fork (`zeros3 fork`)
+//    85885    Snapshots and restore
+//    88564    Structural diff and inspect (introspection)
+//    89132    Pinned file view of a snapshot: ranged reads and directory export (F46, DF140)
+//    91769    Portable snapshot bundles (`zeros3 bundle`)
+//    93708    Delta (thin) snapshot bundles (`zeros3 bundle export -base-snapshot`)
+//    94588    Structured representations: optional tar/SQLite/CAR/Merkle storage (Z3-I0)
+//   114676    Representation-authoritative bodies: pin/representation/delta, closure, revert (Z4-C1)
+//   128782    Global representation-graph optimization: closure cost, search, transitions (B6)
+//   137368    Joint edit histories: one block of edits for a family, composed on read (DF138)
+//   138465    Region-aware similarity discovery: positional fingerprints, posting index, complementary bases (B7)
+//   139604    Cross-format canonical streams: body references, ZIP replay, canonical graph nodes (B8)
+//   141041    Grouped authority records: group log, tombs, seal indexes, compaction (B9)
+//   142278    Reversible executable normalization: ELF/PE parse, Go units, x86 slots, kind 15 (B9)
+//   143733    Verified decoded-window cache (B9)
+//   146506    Deep canonical streams: nested containers, page and block splices, kind 16 (B10)
+//   147851    Windowed and estimated similarity deltas (extracted dcore)
+//   150531    ZN7 model container and ggml quantizers (extracted numcore/qcore) and ZN7 authoritative bodies
+//   158718    Exact Brotli and LZ4 replay (extracted brotliz3/lz4z3): Parquet pages and SST blocks of the hard codecs
+//   164990    Pack protection sets: Reed-Solomon columns, domains, repair (`zeros3 protect`, DF141)
+//   167211    Sparse volumes: typed generation roots, map tree, overlay runs, volume bundles (DF140)
+//   170877    CLI dispatch, HTTP server/startup, and main
+//   191563    Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)
 // =============================================================================
 
 // =============================================================================
@@ -22518,28 +22518,38 @@
 		if level > 0 && len(old) > 0 { // its last child is the edge below, which add replaces
 			old = old[:len(old)-size]
 		}
-		rows := append(slices.Clip(old), add...)
+		// Treat the verified old edge and new rows as one read-only sequence.
+		// Only final node records need an owned copy.
+		rows := add
 		add = nil
 		var last listRef
-		for made := 0; len(rows) > 0; made++ {
+		for made := 0; len(old)+len(rows) > 0; made++ {
 			n, r := 0, listRef{level: uint8(level)}
 			for {
-				row := rows[n*size:]
+				var row []byte
+				if pos := n * size; pos < len(old) {
+					row = old[pos:]
+				} else {
+					row = rows[pos-len(old):]
+				}
 				if level == 0 {
 					r.rows, r.bytes = r.rows+1, r.bytes+int64(binary.LittleEndian.Uint32(row[32:]))
 				} else {
 					c := listChild(row, 0)
 					r.rows, r.bytes = r.rows+c.rows, r.bytes+c.bytes
 				}
-				if n++; len(rows) == n*size || n == listNodeMax || n >= listNodeMin && binary.LittleEndian.Uint32(row)%listNodeCut == 0 {
+				if n++; len(old)+len(rows) == n*size || n == listNodeMax || n >= listNodeMin && binary.LittleEndian.Uint32(row)%listNodeCut == 0 {
 					break
 				}
 			}
 			data := make([]byte, listNodeHeader, listNodeHeader+n*size)
 			copy(data, listNodeMagic)
 			data[4] = byte(level)
-			data = append(data, rows[:n*size]...)
-			rows = rows[n*size:]
+			take := min(len(old), n*size)
+			data = append(data, old[:take]...)
+			old = old[take:]
+			data = append(data, rows[:n*size-take]...)
+			rows = rows[n*size-take:]
 			r.sum, r.n = sha256.Sum256(data), uint32(len(data))
 			if made > 0 || r.sum != edgeSum[level] {
 				nodes = append(nodes, segRecord{sum: r.sum, data: data})
@@ -22552,7 +22562,6 @@
 	}
 	return listRef{}, nil, errors.New("chunk list: too many levels")
 }
-
 // rowChunkRefs returns validated 36-byte rows as chunk references.
 func rowChunkRefs(rows []byte) []chunkRef {
 	n := len(rows) / manifestBinChunk
@@ -135530,7 +135539,7 @@
 // from. Do not edit by hand.
 //
 // BEGIN rgProducerSource
-const rgProducerSource = "3ee5712825b8d61e630cb94645ebc09d6cef3566e8b11da6d6c320196553f8dd"
+const rgProducerSource = "9d62d9715b8b8234cae4f7ea468866a55af976b91d4a9bbafdf1ea5faed24f60"
 
 // END rgProducerSource
 
```


## Complete independent evidence

The ZIP below contains the exact original per-study files, including source/tests, native or reference patch if present, and raw measurements. Decode the base64 block, verify SHA-256 34ed8ce0f36e60ab569a976913385abb4465957a0c36e59066b5a8546cab26a8, then unzip. Use the recorded exact owner pin; this is not consolidated code.

```base64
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
YXRpdmUtcGFuZWwudHh0UEsBAhQDFAAAAAgAr3uZXRJt3LqWDgAA+SwAAAwAAAAAAAAAAAAAAIAB
ExkAAG5hdGl2ZS5wYXRjaFBLAQIUAxQAAAAIAK97mV0SzUp+BAAAAAIAAAAKAAAAAAAAAAAAAACA
AdMnAABwYW5lbC5leGl0UEsBAhQDFAAAAAgAr3uZXVP+lyWlCAAArVQAAAkAAAAAAAAAAAAAAIAB
/ycAAHBhbmVsLnR4dFBLAQIUAxQAAAAIAK97mV0SzUp+BAAAAAIAAAAPAAAAAAAAAAAAAACAAcsw
AAByYWNlLWJ1aWxkLmV4aXRQSwECFAMUAAAACACve5ldAAAAAAIAAAAAAAAADgAAAAAAAAAAAAAA
gAH8MAAAcmFjZS1idWlsZC50eHRQSwECFAMUAAAACACve5ldEs1KfgQAAAACAAAADwAAAAAAAAAA
AAAAgAEqMQAAcmFjZS1wYW5lbC5leGl0UEsBAhQDFAAAAAgAr3uZXWXJY8gvCAAAx1AAAA4AAAAA
AAAAAAAAAIABWzEAAHJhY2UtcGFuZWwudHh0UEsBAhQDFAAAAAgAr3uZXSDs8wg4BQAAKQwAABgA
AAAAAAAAAAAAAIABtjkAAHJlZmVyZW5jZS1wYW5lbC10ZXN0LnR4dFBLAQIUAxQAAAAIAK97mV38
PdSXQgAAAEEAAAAKAAAAAAAAAAAAAACAASQ/AAByZXBsYXkudHh0UEsBAhQDFAAAAAgAr3uZXQAA
AAACAAAAAAAAAA4AAAAAAAAAAAAAAIABjj8AAHNvdXJjZS1tYXAudHh0UEsBAhQDFAAAAAgAr3uZ
XVKFKN4CIAAAimoAAB8AAAAAAAAAAAAAAIABvD8AAHplcm9zM19iYWNrbG9nX2lkZW50aXR5X3Rl
c3QuZ29QSwECFAMUAAAACACve5ldpYbOu20EAAAiEgAAKAAAAAAAAAAAAAAAgAH7XwAAemVyb3Mz
X2JhY2tsb2dfbGlzdDI1NV9yZWZlcmVuY2VfdGVzdC5nb1BLAQIUAxQAAAAIAK97mV3juFiF2QMA
AMQIAAAkAAAAAAAAAAAAAACAAa5kAAB6ZXJvczNfYmFja2xvZ19saXN0MjU1X3N0b2NrX3Rlc3Qu
Z29QSwECFAMUAAAACACve5ldKpmiBNAGAABSEQAAHgAAAAAAAAAAAAAAgAHJaAAAemVyb3MzX2Jh
Y2tsb2dfbGlzdDI1NV90ZXN0LmdvUEsBAhQDFAAAAAgAr3uZXX6ZCVK+BgAAGxEAAB4AAAAAAAAA
AAAAAIAB1W8AAHplcm9zM19iYWNrbG9nX3NlYWwxOTlfdGVzdC5nb1BLBQYAAAAAGQAZAEIGAADP
dgAAAAA=
```
