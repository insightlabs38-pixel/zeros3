# Native compact remote read-index directory with retained charge

**Accepted independent DF147 patch**, Dot REMOTE-01 successor to held263, independent of LRU patches262/264. Owner 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de/source de6605d6d733d87d1abbf3f839be305e9b36b86d. Exact replay ce25ef8151d5c9ffcb5c8af105590f9c84cc7464.

A verified remote read index already contains its sorted original wire directory. In the internal cache, at least four entries and a representable raw extent use that immutable directory plus an exact uint32 vector of each payload start, rather than a second forty-byte per-entry parsed descriptor. Existing ordinary parser remains wide; the internal compact and wide forms perform the same header, row, length and coverage validations and native original digest verification. Lookup returns exactly the same byte slice and record kind. The cache charges actual retained raw/backing arrays and root/compact descriptor structs, rather than only the original wire bytes. Existing byte budget, LRU order and one-oversized-entry behavior are unchanged.

Reference and final native tests use complete verified raw packs of two authentic families, 1/2/4/8/128/512/2048 records (ELF1996 unique largest). All indexed records, ordinary misses and original wire bytes retained exactly. Final native range test creates actual separate local S3-compatible store and native offloaded objects from authentic ELF windows, with four native indexes, three compact and one ordinary fallback, actual total cache charge7,588 B. Independent concurrent actual native 4KiB ranges and complete source reads match exactly; native deep Verify, focused real native range race0.51s and compiled producer identity passed. Initial standalone test compilation errors were old convenience method names; corrected test wrappers are retained without changes to the native candidate.

| Genuine raw sidecar | Stock backing bytes (wire+vector) | Compact backing bytes (wire+vector+compact descriptor) |
|---|---:|---:|
| 8 entries |1744|1504|
| 128 entries |27664|23104|
| 512 entries |110608|92224|
| 2048 entries |442320|368640|
| ELF1996 entries |431120|359312|

This reduces the actual large parsed backing ~16–17% while still charging actual retained memory. For 512-entry 65,536 lookups, CLDR stock5.22→4.40ms and ELF5.60→4.34ms; other large lanes similar or mixed. Small ordinary fallback remains wide, so no unnecessary compact descriptor. No end-to-end network throughput or default full-cache hit rate claim. Actual remote range/whole integrity separately qualified.

Reproduce exact owner+native.patch, Go1.27, ZEROS3_BACKLOG_251_ROOT with pinned real sources; TestBacklogRemote265Compact, TestBacklogRemote265NativeRange and TestDF45ProducerIdentity; focused race TestBacklogRemote265NativeRange. Separate reference-only raw-directory experiment included. No cumulative integration.


## Independent native patch

```diff
--- a/zeros3.go
+++ b/zeros3.go
@@ -133,38 +133,38 @@
 //    61478    Physical tiers: status and pack movement (`zeros3 tier`)
 //    62390    Content-aware tier policy and rebalance (`zeros3 tier policy|rebalance`)
 //    63654    Remote pack bodies: index stubs, read indexes, ranged-GET and disk page caches, offload/recall/collect (`zeros3 remote`)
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
+//    68167    Managed remote repository: registry, protected backup roots, owner fence, backup create/verify/release/restore (DF38)
+//    71486    Planned store handoff: seal, verified move, one-way commit (`zeros3 handoff`, DF142)
+//    72691    Streaming object reads (full and ranged GET), verified chunk cache, pipelining
+//    73691    Delta sync client, credentials, and parallel transfer
+//    78506    Bulk logical-chunk transport (v2)
+//    79447    Recursive directory sync
+//    80412    Remote replication (`zeros3 replicate`)
+//    81794    Peer-assisted corruption repair (`zeros3 repair`)
+//    82780    Namespace (prefix/bucket) replication
+//    85711    Copy-on-write namespace fork (`zeros3 fork`)
+//    85919    Snapshots and restore
+//    88598    Structural diff and inspect (introspection)
+//    89166    Pinned file view of a snapshot: ranged reads and directory export (F46, DF140)
+//    91803    Portable snapshot bundles (`zeros3 bundle`)
+//    93742    Delta (thin) snapshot bundles (`zeros3 bundle export -base-snapshot`)
+//    94622    Structured representations: optional tar/SQLite/CAR/Merkle storage (Z3-I0)
+//   114710    Representation-authoritative bodies: pin/representation/delta, closure, revert (Z4-C1)
+//   128816    Global representation-graph optimization: closure cost, search, transitions (B6)
+//   137402    Joint edit histories: one block of edits for a family, composed on read (DF138)
+//   138499    Region-aware similarity discovery: positional fingerprints, posting index, complementary bases (B7)
+//   139638    Cross-format canonical streams: body references, ZIP replay, canonical graph nodes (B8)
+//   141075    Grouped authority records: group log, tombs, seal indexes, compaction (B9)
+//   142312    Reversible executable normalization: ELF/PE parse, Go units, x86 slots, kind 15 (B9)
+//   143767    Verified decoded-window cache (B9)
+//   146540    Deep canonical streams: nested containers, page and block splices, kind 16 (B10)
+//   147885    Windowed and estimated similarity deltas (extracted dcore)
+//   150565    ZN7 model container and ggml quantizers (extracted numcore/qcore) and ZN7 authoritative bodies
+//   158752    Exact Brotli and LZ4 replay (extracted brotliz3/lz4z3): Parquet pages and SST blocks of the hard codecs
+//   165024    Pack protection sets: Reed-Solomon columns, domains, repair (`zeros3 protect`, DF141)
+//   167245    Sparse volumes: typed generation roots, map tree, overlay runs, volume bundles (DF140)
+//   170911    CLI dispatch, HTTP server/startup, and main
+//   191597    Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)
 // =============================================================================
 
 // =============================================================================
@@ -66441,8 +66441,13 @@
 	rawLog  uint8
 	align   int64
 	entries []remoteReadEntry
+	compact *remoteReadIndexCompact
 	bytes   int64
 }
+type remoteReadIndexCompact struct {
+	raw     []byte   // original verified wire bytes
+	offsets []uint32 // starting data offset for each directory row
+}
 
 // rawGrid returns where the second raw block of a record whose payload is
 // [o, o+l) starts (the first grid point after o) and the number of blocks.
@@ -66464,6 +66469,22 @@
 }
 
 func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {
+	if ri.compact != nil {
+		c := ri.compact
+		i := sort.Search(len(c.offsets), func(i int) bool {
+			p := remoteReadIndexHeader + i*remoteReadIndexEntry
+			return binary.LittleEndian.Uint64(c.raw[p:]) >= off
+		})
+		if i >= len(c.offsets) {
+			return remoteReadEntry{}, false
+		}
+		p := remoteReadIndexHeader + i*remoteReadIndexEntry
+		if binary.LittleEndian.Uint64(c.raw[p:]) != off {
+			return remoteReadEntry{}, false
+		}
+		at, n := int(c.offsets[i]), int(binary.LittleEndian.Uint32(c.raw[p+12:]))
+		return remoteReadEntry{off: off, kind: c.raw[p+8], data: c.raw[at : at+n : at+n]}, true
+	}
 	i, ok := slices.BinarySearchFunc(ri.entries, off, func(e remoteReadEntry, off uint64) int { return cmp.Compare(e.off, off) })
 	if !ok {
 		return remoteReadEntry{}, false
@@ -66574,6 +66595,9 @@
 
 // parseRemoteReadIndex validates a read index; the entries alias b.
 func parseRemoteReadIndex(b []byte) (*remoteReadIndex, error) {
+	return parseRemoteReadIndexMode(b, false)
+}
+func parseRemoteReadIndexMode(b []byte, compact bool) (*remoteReadIndex, error) {
 	bad := func(why string) (*remoteReadIndex, error) { return nil, fmt.Errorf("read index: %s", why) }
 	if len(b) < remoteReadIndexHeader || string(b[:4]) != remoteReadIndexMagic || b[4] != remoteReadIndexVersion {
 		return bad("bad header")
@@ -66587,14 +66611,24 @@
 		return bad("bad entry count")
 	}
 	at := remoteReadIndexHeader + int(count)*remoteReadIndexEntry
-	ri.entries = make([]remoteReadEntry, count)
-	for i := range ri.entries {
+	if compact && count >= 4 && uint64(len(b)) <= math.MaxUint32 {
+		ri.compact = &remoteReadIndexCompact{raw: b, offsets: make([]uint32, count)}
+	} else {
+		ri.entries = make([]remoteReadEntry, count)
+	}
+	var prev uint64
+	for i := 0; i < int(count); i++ {
 		e := b[remoteReadIndexHeader+i*remoteReadIndexEntry:]
 		off, kind, n := binary.LittleEndian.Uint64(e), e[8], int(binary.LittleEndian.Uint32(e[12:16]))
-		if kind > remoteReadRecord || e[9]|e[10]|e[11] != 0 || i > 0 && off <= ri.entries[i-1].off || n > len(b)-at {
+		if kind > remoteReadRecord || e[9]|e[10]|e[11] != 0 || i > 0 && off <= prev || n > len(b)-at {
 			return bad(fmt.Sprintf("bad entry %d", i))
 		}
-		ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}
+		if ri.compact != nil {
+			ri.compact.offsets[i] = uint32(at)
+		} else {
+			ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}
+		}
+		prev = off
 		at += n
 	}
 	if at != len(b) {
@@ -66603,6 +66637,15 @@
 	return ri, nil
 }
 
+// cacheBytes is the retained index backing, not merely the serialized byte length.
+func (ri *remoteReadIndex) cacheBytes() int64 {
+	n := ri.bytes + int64(reflect.TypeFor[remoteReadIndex]().Size()) + int64(reflect.TypeFor[remoteReadEntry]().Size())*int64(cap(ri.entries))
+	if ri.compact != nil {
+		n += int64(reflect.TypeFor[remoteReadIndexCompact]().Size()) + 4*int64(cap(ri.compact.offsets))
+	}
+	return n
+}
+
 // remoteReadIndexes caches parsed read indexes by stub path and digest (LRU).
 var remoteReadIndexes = struct {
 	sync.Mutex
@@ -66644,7 +66687,7 @@
 		log.Printf("zeros3: read index of offloaded pack %s does not match its sidecar; reading records whole", b.side.ID)
 		return nil
 	}
-	ri, err := parseRemoteReadIndex(buf)
+	ri, err := parseRemoteReadIndexMode(buf, true)
 	if err != nil {
 		log.Printf("zeros3: offloaded pack %s: %v; reading records whole", b.side.ID, err)
 		return nil
@@ -66654,11 +66697,11 @@
 	if old := c.m[k]; old != nil {
 		return old
 	}
-	c.m[k], c.order, c.used = ri, append(c.order, k), c.used+ri.bytes
+	c.m[k], c.order, c.used = ri, append(c.order, k), c.used+ri.cacheBytes()
 	for c.used > remoteReadIndexCacheBytes && len(c.order) > 1 {
 		v := c.order[0]
 		c.order = c.order[1:]
-		c.used -= c.m[v].bytes
+		c.used -= c.m[v].cacheBytes()
 		delete(c.m, v)
 	}
 	return ri
@@ -135530,7 +135573,7 @@
 // from. Do not edit by hand.
 //
 // BEGIN rgProducerSource
-const rgProducerSource = "3ee5712825b8d61e630cb94645ebc09d6cef3566e8b11da6d6c320196553f8dd"
+const rgProducerSource = "923295759a34bd4c69f5717408b9c39cb7a56e03695c9f81c60943241e611de1"
 
 // END rgProducerSource
 
```


## Complete independent evidence

The ZIP below contains the exact original per-study files, including source/tests, native or reference patch if present, and raw measurements. Decode the base64 block, verify SHA-256 6fa859c33b4b7b5742d5971790e5fe406701d6d8b7938a3a8d31c4405f32e015, then unzip. Use the recorded exact owner pin; this is not consolidated code.

```base64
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
```
