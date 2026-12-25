# Reserve exact whole paged manifest view capacity

**Accepted independent native DF147 patch**, owner 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de and engine de6605d6d733d87d1abbf3f839be305e9b36b86d. Exact replay 1983de22c263e5f97182e48be44174f56c9b84a3. Not dependent on mark patch251.

When the request covers the entire immutable list tree and its validated row count is at most 65,536, reserve the exact existing digest and cumulative-end backing capacity before the existing walk. If the requested range includes the tail, include its exact row count. Small partial ranges, tail-only ranges, and larger trees retain the incumbent incremental behavior. Every existing node access, parse, validation and returned field remains identical. No cache, wire format or publication change.

Actual DF147 native 32MiB CLDR and 128MiB ELF objects, four further appends (212/1,628 tree rows respectively), exact whole and tree-only materialization, tail-boundary cases and 80 randomized ranges. Compare every returned view field against the exact existing native implementation in the same binary. Check real byte ranges through native serving, actual whole streamed SHA against source bytes, four concurrent independent view computations, normal compiled producer identity and final race test on both source families. The earlier reference panel is preserved separately.

| 128 repeated view constructions | Stock / reserve median ms | Allocated bytes stock / reserve |
|---|---:|---:|
| CLDR whole | 2.174 / 0.952 | 4992000 / 1359872 |
| ELF whole | 11.874 / 3.777 | 32386056 / 9306112 |
| CLDR tree only | 1.008 / 0.514 | 3779584 / 1179648 |
| ELF tree only | 8.419 / 4.415 | 32386064 / 9306112 |

Whole view allocation falls 71–73%; observed metadata construction wall falls 56–68%. Tail and partial range controls allocate the same bytes. These are metadata view construction costs, not end-to-end throughput claims; source bytes separately verified. Native replay and final race receipts included. No cumulative or full gate claim.

Reproduce with Go 1.27, exact owner and native.patch, accompanying native tests and fixture SHA. Set ZEROS3_BACKLOG_251_ROOT; run TestBacklogView253WholeAndRange and TestDF45ProducerIdentity; repeat the first with -race. Reference source is supplementary and is not required when compiling the native patch.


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
+//    23854    Visibility journal (append-only, checksummed)
+//    26451    Store: format, namespace, and object CRUD
+//    27372    Compact namespace generations: paged tables, sorted overlays, consolidation (B3)
+//    30282    Sealed journal history: compressed segments behind the durable log (DF40)
+//    31819    Folded journal history: runs of what a range still means (DF144)
+//    35899    Version history/restore, history pruning, ListObjectsV2
+//    36726    SigV4 authentication (header and presigned-URL)
+//    38001    Request payload checksums and S3-shaped XML error/response types
+//    38726    HTTP routing and S3 operation handlers
+//    39610    Conditional operations (PUT/GET/HEAD preconditions)
+//    39830    Append to an object: write offset, retry identity, native path, lanes (DF143, DF147)
+//    40991    Durable operation receipts (DF146)
+//    43194    CopyObject
+//    43507    Multipart upload
+//    45523    Stats and reachability scanning
+//    50342    Verify
+//    51224    Store locking and safe offline GC
+//    51572    Offline compaction (`zeros3 compact`)
+//    53347    Pack reclamation and repacking (`zeros3 repack`)
+//    55711    Reconstruction-ordered pack layout: co-access probes, anchors, estimator (B5)
+//    56171    Online maintenance: epochs, pins, live GC and repack (B4)
+//    60827    Optimization scheduling: dirty families, bounded slices (DF27)
+//    61486    Physical tiers: status and pack movement (`zeros3 tier`)
+//    62398    Content-aware tier policy and rebalance (`zeros3 tier policy|rebalance`)
+//    63662    Remote pack bodies: index stubs, read indexes, ranged-GET and disk page caches, offload/recall/collect (`zeros3 remote`)
+//    68132    Managed remote repository: registry, protected backup roots, owner fence, backup create/verify/release/restore (DF38)
+//    71451    Planned store handoff: seal, verified move, one-way commit (`zeros3 handoff`, DF142)
+//    72656    Streaming object reads (full and ranged GET), verified chunk cache, pipelining
+//    73656    Delta sync client, credentials, and parallel transfer
+//    78471    Bulk logical-chunk transport (v2)
+//    79412    Recursive directory sync
+//    80377    Remote replication (`zeros3 replicate`)
+//    81759    Peer-assisted corruption repair (`zeros3 repair`)
+//    82745    Namespace (prefix/bucket) replication
+//    85676    Copy-on-write namespace fork (`zeros3 fork`)
+//    85884    Snapshots and restore
+//    88563    Structural diff and inspect (introspection)
+//    89131    Pinned file view of a snapshot: ranged reads and directory export (F46, DF140)
+//    91768    Portable snapshot bundles (`zeros3 bundle`)
+//    93707    Delta (thin) snapshot bundles (`zeros3 bundle export -base-snapshot`)
+//    94587    Structured representations: optional tar/SQLite/CAR/Merkle storage (Z3-I0)
+//   114675    Representation-authoritative bodies: pin/representation/delta, closure, revert (Z4-C1)
+//   128781    Global representation-graph optimization: closure cost, search, transitions (B6)
+//   137367    Joint edit histories: one block of edits for a family, composed on read (DF138)
+//   138464    Region-aware similarity discovery: positional fingerprints, posting index, complementary bases (B7)
+//   139603    Cross-format canonical streams: body references, ZIP replay, canonical graph nodes (B8)
+//   141040    Grouped authority records: group log, tombs, seal indexes, compaction (B9)
+//   142277    Reversible executable normalization: ELF/PE parse, Go units, x86 slots, kind 15 (B9)
+//   143732    Verified decoded-window cache (B9)
+//   146505    Deep canonical streams: nested containers, page and block splices, kind 16 (B10)
+//   147850    Windowed and estimated similarity deltas (extracted dcore)
+//   150530    ZN7 model container and ggml quantizers (extracted numcore/qcore) and ZN7 authoritative bodies
+//   158717    Exact Brotli and LZ4 replay (extracted brotliz3/lz4z3): Parquet pages and SST blocks of the hard codecs
+//   164989    Pack protection sets: Reed-Solomon columns, domains, repair (`zeros3 protect`, DF141)
+//   167210    Sparse volumes: typed generation roots, map tree, overlay runs, volume bundles (DF140)
+//   170876    CLI dispatch, HTTP server/startup, and main
+//   191562    Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)
 // =============================================================================
 
 // =============================================================================
@@ -22738,6 +22738,15 @@
 		return v, nil
 	}
 	v.base, v.sums, v.ends = -1, nil, nil
+	// Whole-list materialization knows the number of rows before walking.
+	// Keep larger trees on the incremental allocation path.
+	if from == 0 && to >= sm.base && sm.list.rows <= 1<<16 {
+		n := int(sm.list.rows)
+		if to > sm.base {
+			n += len(sm.ends)
+		}
+		v.sums, v.ends = make([]byte, 0, n*32), make([]int64, 0, n)
+	}
 	err := listWalk(sm.list, 0, from, to, s.listNodeServed, func(r *listRef, _, rows []byte, at int64, err error) {
 		if err != nil || r.level != 0 {
 			return
@@ -22761,7 +22770,6 @@
 	}
 	return v, nil
 }
-
 // listWhole is sm with its whole list.
 func (s *Store) listWhole(sm *servedManifest) (*servedManifest, error) {
 	return s.listView(sm, 0, sm.man.TotalLength)
@@ -135530,7 +135538,7 @@
 // from. Do not edit by hand.
 //
 // BEGIN rgProducerSource
-const rgProducerSource = "3ee5712825b8d61e630cb94645ebc09d6cef3566e8b11da6d6c320196553f8dd"
+const rgProducerSource = "aebcf21c43f0fe00cadc997a6af02374243f044416181abd9342bb25497313e1"
 
 // END rgProducerSource
 
```


## Complete independent evidence

The ZIP below contains the exact original per-study files, including source/tests, native or reference patch if present, and raw measurements. Decode the base64 block, verify SHA-256 82880e46569d47f1a7909b5ead15cdb7a996a9e6451b16cf8b51acb2960505a7, then unzip. Use the recorded exact owner pin; this is not consolidated code.

```base64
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
AhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAABEAAAAAAAAAAAAAAIABHAoAAG5hdGl2ZS1wYW5lbC5l
eGl0UEsBAhQDFAAAAAgAr3uZXaYGSPtoBgAA1T0AABAAAAAAAAAAAAAAAIABTwoAAG5hdGl2ZS1w
YW5lbC50eHRQSwECFAMUAAAACACve5ldoSMZtwgNAAByKAAADAAAAAAAAAAAAAAAgAHlEAAAbmF0
aXZlLnBhdGNoUEsBAhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAAAoAAAAAAAAAAAAAAIABFx4AAHBh
bmVsLmV4aXRQSwECFAMUAAAACACve5ldscisJ3sDAADUHQAACQAAAAAAAAAAAAAAgAFDHgAAcGFu
ZWwudHh0UEsBAhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAAA8AAAAAAAAAAAAAAIAB5SEAAHJhY2Ut
YnVpbGQuZXhpdFBLAQIUAxQAAAAIAK97mV0AAAAAAgAAAAAAAAAOAAAAAAAAAAAAAACAARYiAABy
YWNlLWJ1aWxkLnR4dFBLAQIUAxQAAAAIAK97mV0SzUp+BAAAAAIAAAAPAAAAAAAAAAAAAACAAUQi
AAByYWNlLXBhbmVsLmV4aXRQSwECFAMUAAAACACve5ldqcDU2qIDAAD5HQAADgAAAAAAAAAAAAAA
gAF1IgAAcmFjZS1wYW5lbC50eHRQSwECFAMUAAAACACve5ldH8208NwEAADxCwAAGAAAAAAAAAAA
AAAAgAFDJgAAcmVmZXJlbmNlLXBhbmVsLXRlc3QudHh0UEsBAhQDFAAAAAgAr3uZXeq05tFDAAAA
QQAAAAoAAAAAAAAAAAAAAIABVSsAAHJlcGxheS50eHRQSwECFAMUAAAACACve5ldAAAAAAIAAAAA
AAAADgAAAAAAAAAAAAAAgAHAKwAAc291cmNlLW1hcC50eHRQSwECFAMUAAAACACve5ldUoUo3gIg
AACKagAAHwAAAAAAAAAAAAAAgAHuKwAAemVyb3MzX2JhY2tsb2dfaWRlbnRpdHlfdGVzdC5nb1BL
AQIUAxQAAAAIAK97mV1+mQlSvgYAABsRAAAeAAAAAAAAAAAAAACAAS1MAAB6ZXJvczNfYmFja2xv
Z19zZWFsMTk5X3Rlc3QuZ29QSwECFAMUAAAACACve5ldWO4FZp8CAABOBQAAKAAAAAAAAAAAAAAA
gAEnUwAAemVyb3MzX2JhY2tsb2dfdmlldzI1M19yZWZlcmVuY2VfdGVzdC5nb1BLAQIUAxQAAAAI
AK97mV1QPGkfCAIAAAgEAAAkAAAAAAAAAAAAAACAAQxWAAB6ZXJvczNfYmFja2xvZ192aWV3MjUz
X3N0b2NrX3Rlc3QuZ29QSwECFAMUAAAACACve5ld50p9mbgFAAC0DgAAHgAAAAAAAAAAAAAAgAFW
WAAAemVyb3MzX2JhY2tsb2dfdmlldzI1M190ZXN0LmdvUEsFBgAAAAAZABkAQgYAAEpeAAAAAA==
```
