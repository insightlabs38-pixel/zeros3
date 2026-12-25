# Selective direct reference materialization from native paged lists

**Accepted independent DF147 patch**, owner 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de, source de6605d6d733d87d1abbf3f839be305e9b36b86d. Final exact replay 058e18a0cba2450d2bc26a9b2db2259ebe31c270; earlier broad reference d2a821fc8a50c539812a664efccd6af33482e7d4 is separately retained.

For a fully decoded reference request that does not need the packed binary row array, stream each validated leaf's chunk lengths and exact hexadecimal digest into the ordinary contiguous reference array and digest slab. Apply only to 1,024–65,536 rows; other sizes use the original materializing helper without a second header parse. Keep the packed-row return path unchanged for its existing callers. Route existing whole-manifest, paged verified refs and bundle image decoding through the direct path. Every node read, parse, order and full surrounding verification remains identical; no format or persistent data change.

Actual CLDR and ELF DF147 objects 32/128MiB, 12 appended roots/family with 2,658/19,650 rows total, exact all reference fields in both text/numeric modes plus ordered getter identity. Test the ordinary packed-row branch separately, actual wholeManifest, verified readManifestSHA and bundle image parse, native CopyObject and deep Verify, concurrent independent request handles. Final normal compiled producer identity and final focused race passed on both actual families.

| 16×12 actual manifest expansions | Stock / narrow median ms | Allocated bytes stock / narrow |
|---|---:|---:|
| ELF fresh handles | 50.17 / 52.29 | 54746112 / 42163424 |
| ELF shared scan memo | 24.48 / 21.32 | 41675688 / 29092832 |
| CLDR fresh (fallback) | 11.76 / 10.57 | 7593984 / 7593984 |
| CLDR shared (fallback) | 4.19 / 4.30 | 5780608 / 5780608 |

Selected large reference construction saves 23–30% allocation; shared memo median improves 13%, fresh wall is about 4% slower in the final panel. Broad reference covered the smaller CLDR path but showed inconsistent/slower wall in the native trial, so the final threshold preserves old behavior there. No end-to-end throughput claim. Exact native patch replay and final race logs included.

Reproduce Go 1.27 and exact owner plus final native.patch, with ZEROS3_BACKLOG_251_ROOT pointing at pinned sources. Run TestBacklogManifest256Refs, TestDF45ProducerIdentity, and focused race TestBacklogManifest256Refs. No cumulative integration.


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
+//    23894    Visibility journal (append-only, checksummed)
+//    26491    Store: format, namespace, and object CRUD
+//    27412    Compact namespace generations: paged tables, sorted overlays, consolidation (B3)
+//    30322    Sealed journal history: compressed segments behind the durable log (DF40)
+//    31859    Folded journal history: runs of what a range still means (DF144)
+//    35941    Version history/restore, history pruning, ListObjectsV2
+//    36768    SigV4 authentication (header and presigned-URL)
+//    38043    Request payload checksums and S3-shaped XML error/response types
+//    38768    HTTP routing and S3 operation handlers
+//    39652    Conditional operations (PUT/GET/HEAD preconditions)
+//    39872    Append to an object: write offset, retry identity, native path, lanes (DF143, DF147)
+//    41033    Durable operation receipts (DF146)
+//    43236    CopyObject
+//    43549    Multipart upload
+//    45565    Stats and reachability scanning
+//    50384    Verify
+//    51266    Store locking and safe offline GC
+//    51614    Offline compaction (`zeros3 compact`)
+//    53389    Pack reclamation and repacking (`zeros3 repack`)
+//    55753    Reconstruction-ordered pack layout: co-access probes, anchors, estimator (B5)
+//    56213    Online maintenance: epochs, pins, live GC and repack (B4)
+//    60869    Optimization scheduling: dirty families, bounded slices (DF27)
+//    61528    Physical tiers: status and pack movement (`zeros3 tier`)
+//    62440    Content-aware tier policy and rebalance (`zeros3 tier policy|rebalance`)
+//    63704    Remote pack bodies: index stubs, read indexes, ranged-GET and disk page caches, offload/recall/collect (`zeros3 remote`)
+//    68174    Managed remote repository: registry, protected backup roots, owner fence, backup create/verify/release/restore (DF38)
+//    71493    Planned store handoff: seal, verified move, one-way commit (`zeros3 handoff`, DF142)
+//    72698    Streaming object reads (full and ranged GET), verified chunk cache, pipelining
+//    73698    Delta sync client, credentials, and parallel transfer
+//    78513    Bulk logical-chunk transport (v2)
+//    79454    Recursive directory sync
+//    80419    Remote replication (`zeros3 replicate`)
+//    81801    Peer-assisted corruption repair (`zeros3 repair`)
+//    82787    Namespace (prefix/bucket) replication
+//    85718    Copy-on-write namespace fork (`zeros3 fork`)
+//    85926    Snapshots and restore
+//    88605    Structural diff and inspect (introspection)
+//    89173    Pinned file view of a snapshot: ranged reads and directory export (F46, DF140)
+//    91810    Portable snapshot bundles (`zeros3 bundle`)
+//    93749    Delta (thin) snapshot bundles (`zeros3 bundle export -base-snapshot`)
+//    94629    Structured representations: optional tar/SQLite/CAR/Merkle storage (Z3-I0)
+//   114717    Representation-authoritative bodies: pin/representation/delta, closure, revert (Z4-C1)
+//   128823    Global representation-graph optimization: closure cost, search, transitions (B6)
+//   137409    Joint edit histories: one block of edits for a family, composed on read (DF138)
+//   138506    Region-aware similarity discovery: positional fingerprints, posting index, complementary bases (B7)
+//   139645    Cross-format canonical streams: body references, ZIP replay, canonical graph nodes (B8)
+//   141082    Grouped authority records: group log, tombs, seal indexes, compaction (B9)
+//   142319    Reversible executable normalization: ELF/PE parse, Go units, x86 slots, kind 15 (B9)
+//   143774    Verified decoded-window cache (B9)
+//   146547    Deep canonical streams: nested containers, page and block splices, kind 16 (B10)
+//   147892    Windowed and estimated similarity deltas (extracted dcore)
+//   150572    ZN7 model container and ggml quantizers (extracted numcore/qcore) and ZN7 authoritative bodies
+//   158759    Exact Brotli and LZ4 replay (extracted brotliz3/lz4z3): Parquet pages and SST blocks of the hard codecs
+//   165031    Pack protection sets: Reed-Solomon columns, domains, repair (`zeros3 protect`, DF141)
+//   167252    Sparse volumes: typed generation roots, map tree, overlay runs, volume bundles (DF140)
+//   170918    CLI dispatch, HTTP server/startup, and main
+//   191604    Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)
 // =============================================================================
 
 // =============================================================================
@@ -22247,7 +22247,7 @@
 // wholeManifest is unmarshalManifest that also reads a paged manifest's nodes.
 func (s *Store) wholeManifest(data []byte) (m manifestV1, err error) {
 	if isPagedManifest(data) {
-		m, _, err = expandManifest(data, true, true, nil, s.listNodeStored(nil), nil)
+		m, err = expandManifestRefs(data, true, s.listNodeStored(nil))
 		return m, err
 	}
 	return m, unmarshalManifest(data, &m)
@@ -22647,9 +22647,13 @@
 	if err != nil {
 		return m, nil, err
 	}
+	return expandManifestRows(m, tail, refs, get, visit)
+}
+
+func expandManifestRows(m manifestV1, tail []byte, refs bool, get listGetter, visit func(*listRef, []byte, error)) (manifestV1, []byte, error) {
 	l := &m.pages.list
 	rows := make([]byte, 0, min(int(l.rows), 1<<16)*manifestBinChunk+len(tail)) // a longer claim is allocated as its leaves are read
-	err = listWalk(l, 0, 0, l.bytes, get, func(r *listRef, data, nodeRows []byte, _ int64, err error) {
+	err := listWalk(l, 0, 0, l.bytes, get, func(r *listRef, data, nodeRows []byte, _ int64, err error) {
 		if visit != nil {
 			visit(r, data, err)
 		}
@@ -22668,6 +22672,50 @@
 	return m, rows, nil
 }
 
+func expandManifestRefs(data []byte, text bool, get listGetter) (manifestV1, error) {
+	if !isPagedManifest(data) {
+		m, _, e := expandManifest(data, true, text, nil, get, nil)
+		return m, e
+	}
+	m, tail, e := decodePagedManifest(data, false, text, nil)
+	if e != nil {
+		return m, e
+	}
+	l := &m.pages.list
+	if n := l.rows + int64(len(tail)/manifestBinChunk); n < 1024 || n > 1<<16 {
+		m, _, e = expandManifestRows(m, tail, true, get, nil)
+		return m, e
+	}
+	n := int(l.rows) + len(tail)/manifestBinChunk
+	refs := make([]chunkRef, 0, n)
+	var digest strings.Builder
+	digest.Grow(2 * sha256.Size * n)
+	add := func(rows []byte) {
+		for ; len(rows) > 0; rows = rows[manifestBinChunk:] {
+			var h [2 * sha256.Size]byte
+			hex.Encode(h[:], rows[:sha256.Size])
+			digest.Write(h[:])
+			refs = append(refs, chunkRef{Length: int64(binary.LittleEndian.Uint32(rows[sha256.Size:]))})
+		}
+	}
+	e = listWalk(l, 0, 0, l.bytes, get, func(r *listRef, _, rows []byte, _ int64, e error) {
+		if e == nil && r.level == 0 {
+			add(rows)
+		}
+	})
+	if e != nil {
+		return m, e
+	}
+	add(tail)
+	all := digest.String()
+	for i := range refs {
+		refs[i].SHA256 = all[i*2*sha256.Size : (i+1)*2*sha256.Size]
+	}
+	m.pages = nil
+	m.Chunks = refs
+	return m, nil
+}
+
 // listNodeStored returns a getter of verified nodes from storage. h, when not nil, also keeps the nodes read
 // through it, so a scan reads a node that several of its manifests share about once.
 func (s *Store) listNodeStored(h *packHandles) listGetter {
@@ -35829,6 +35877,8 @@
 		if man, _, err = decodePagedManifest(data, false, text, nil); err == nil {
 			man.pages = nil
 		}
+	} else if isPagedManifest(data) {
+		man, err = expandManifestRefs(data, text, s.listNodeStored(h))
 	} else if isBinaryManifest(data) {
 		man, _, err = expandManifest(data, refs, text, nil, s.listNodeStored(h), nil)
 	} else {
@@ -91878,7 +91928,7 @@
 		return m, bundleErr("manifest %s does not match its recorded sha256", uuid)
 	}
 	if nodes != nil {
-		m, _, err = expandManifest(data, true, true, nil, listNodesFrom(nodes), nil)
+		m, err = expandManifestRefs(data, true, listNodesFrom(nodes))
 	} else {
 		err = unmarshalManifest(data, &m)
 	}
@@ -135530,7 +135580,7 @@
 // from. Do not edit by hand.
 //
 // BEGIN rgProducerSource
-const rgProducerSource = "3ee5712825b8d61e630cb94645ebc09d6cef3566e8b11da6d6c320196553f8dd"
+const rgProducerSource = "9eca8138533a984e94107f3f7fc9e066ae4312be8733d6f5673f3cfee3620fed"
 
 // END rgProducerSource
 
```


## Complete independent evidence

The ZIP below contains the exact original per-study files, including source/tests, native or reference patch if present, and raw measurements. Decode the base64 block, verify SHA-256 7ce66c70649faccad6abc58b868de52554447cb052bbc0ee20685486ccfd96df, then unzip. Use the recorded exact owner pin; this is not consolidated code.

```base64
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
Sn4EAAAAAgAAABEAAAAAAAAAAAAAAIAB5C8AAG5hdGl2ZS1idWlsZC5leGl0UEsBAhQDFAAAAAgA
r3uZXQAAAAACAAAAAAAAABAAAAAAAAAAAAAAAIABFzAAAG5hdGl2ZS1idWlsZC50eHRQSwECFAMU
AAAACACve5ldEs1KfgQAAAACAAAAEQAAAAAAAAAAAAAAgAFHMAAAbmF0aXZlLXBhbmVsLmV4aXRQ
SwECFAMUAAAACACve5ldpmMX+lgFAAA8MgAAEAAAAAAAAAAAAAAAgAF6MAAAbmF0aXZlLXBhbmVs
LnR4dFBLAQIUAxQAAAAIAK97mV0Pf8Kz6g8AAHoyAAAMAAAAAAAAAAAAAACAAQA2AABuYXRpdmUu
cGF0Y2hQSwECFAMUAAAACACve5ldEs1KfgQAAAACAAAACgAAAAAAAAAAAAAAgAEURgAAcGFuZWwu
ZXhpdFBLAQIUAxQAAAAIAK97mV0Yv02SggIAADYSAAAJAAAAAAAAAAAAAACAAUBGAABwYW5lbC50
eHRQSwECFAMUAAAACACve5ldEs1KfgQAAAACAAAADwAAAAAAAAAAAAAAgAHpSAAAcmFjZS1idWls
ZC5leGl0UEsBAhQDFAAAAAgAr3uZXQAAAAACAAAAAAAAAA4AAAAAAAAAAAAAAIABGkkAAHJhY2Ut
YnVpbGQudHh0UEsBAhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAAA8AAAAAAAAAAAAAAIABSEkAAHJh
Y2UtcGFuZWwuZXhpdFBLAQIUAxQAAAAIAK97mV3f6hUHhQIAAE0SAAAOAAAAAAAAAAAAAACAAXlJ
AAByYWNlLXBhbmVsLnR4dFBLAQIUAxQAAAAIAK97mV0E6xO8DwUAAJEMAAAYAAAAAAAAAAAAAACA
ASpMAAByZWZlcmVuY2UtcGFuZWwtdGVzdC50eHRQSwECFAMUAAAACACve5ldR6Xfj0IAAABBAAAA
CgAAAAAAAAAAAAAAgAFvUQAAcmVwbGF5LnR4dFBLAQIUAxQAAAAIAK97mV0AAAAAAgAAAAAAAAAO
AAAAAAAAAAAAAACAAdlRAABzb3VyY2UtbWFwLnR4dFBLAQIUAxQAAAAIAK97mV1ShSjeAiAAAIpq
AAAfAAAAAAAAAAAAAACAAQdSAAB6ZXJvczNfYmFja2xvZ19pZGVudGl0eV90ZXN0LmdvUEsBAhQD
FAAAAAgAr3uZXdWzNeudAgAAbwUAACwAAAAAAAAAAAAAAIABRnIAAHplcm9zM19iYWNrbG9nX21h
bmlmZXN0MjU2X3JlZmVyZW5jZV90ZXN0LmdvUEsBAhQDFAAAAAgAr3uZXTqpK5m9AQAAegMAACgA
AAAAAAAAAAAAAIABLXUAAHplcm9zM19iYWNrbG9nX21hbmlmZXN0MjU2X3N0b2NrX3Rlc3QuZ29Q
SwECFAMUAAAACACve5ldksUnbCQHAAAiFQAAIgAAAAAAAAAAAAAAgAEwdwAAemVyb3MzX2JhY2ts
b2dfbWFuaWZlc3QyNTZfdGVzdC5nb1BLAQIUAxQAAAAIAK97mV1+mQlSvgYAABsRAAAeAAAAAAAA
AAAAAACAAZR+AAB6ZXJvczNfYmFja2xvZ19zZWFsMTk5X3Rlc3QuZ29QSwUGAAAAACgAKAA4CgAA
joUAAAAA
```
