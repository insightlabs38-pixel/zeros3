# Native adaptive exact remote read-index LRU

**Accepted independent DF147 patch and successor/alternative to tail-only262**, Dot REMOTE-02. Owner 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de/source de6605d6d733d87d1abbf3f839be305e9b36b86d. Final replay aea3ae43771ff76c9ed81dd70bcd76707d7a8bf5. Earlier always-intrusive reference cffe5138525fb62fbb167cca1c79f74f8b2e22e8 is retained separately.

Keep exact LRU, native map identity, cache budget, validation and eviction unchanged. For up to 32 entries, retain the existing slice order with the most-recent no-op. Promote at 33 to an intrusive order of reusable stable slot indices and exact key→slot mapping; demote at 16 to release large ordering state. The original cache reset convention (map, order=nil, used=0) drops all ordering state; no owner test changes. Eviction clears keys and recycles slots rather than growing indefinitely. The cache's byte charge is deliberately unchanged here; sidecar backing economics are separate 263/265.

Actual 512 native verified local stub indexes from distinct authentic ELF windows. Compare exact original slice order against actual native readIndex over one/8/32/64/256/512 stubs, 65,536 repeated/locality/random hits; all returned metadata and final order identical. Actual native cold admission transitions under 64-entry then 16-entry cap, exact order, accounting, slot recycling and demotion, plus four concurrent readers. Normal compiled producer identity and final focused complete race pass.

| Actual warm local cache trace | Stock / adaptive median ms |
|---|---:|
| 8 entries, same |4.47 / 2.22|
| 8 entries, random |4.22 / 4.26|
| 32 entries, burst |8.52 / 2.92|
| 32 entries, random |9.39 / 8.90|
| 512 entries, same |103.16 / 6.27|
| 512 entries, burst |96.28 / 4.28|
| 512 entries, random |68.30 / 8.03|

No per-hit growth allocation. A 512-entry initial order construction allocates 37,472→145,976 bytes (broad always-intrusive 157,448 bytes); the extra key→slot and node state is an explicit small memory/construction cost for large directories, released on demotion, not charged against the raw index budget in this independent patch. Small-cache existing slice avoids that cost. Steady-state native local random hits are 8.5× faster in the 512 case; no end-to-end remote throughput claim.

Reproduce exact owner+native.patch, Go1.27, ZEROS3_BACKLOG_251_ROOT with pinned authentic ELF, TestBacklogRemote264Native and TestDF45ProducerIdentity; repeat actual panel with race. Broad reference and final adaptive panel included; no cumulative integration.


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
+//    68236    Managed remote repository: registry, protected backup roots, owner fence, backup create/verify/release/restore (DF38)
+//    71555    Planned store handoff: seal, verified move, one-way commit (`zeros3 handoff`, DF142)
+//    72760    Streaming object reads (full and ranged GET), verified chunk cache, pipelining
+//    73760    Delta sync client, credentials, and parallel transfer
+//    78575    Bulk logical-chunk transport (v2)
+//    79516    Recursive directory sync
+//    80481    Remote replication (`zeros3 replicate`)
+//    81863    Peer-assisted corruption repair (`zeros3 repair`)
+//    82849    Namespace (prefix/bucket) replication
+//    85780    Copy-on-write namespace fork (`zeros3 fork`)
+//    85988    Snapshots and restore
+//    88667    Structural diff and inspect (introspection)
+//    89235    Pinned file view of a snapshot: ranged reads and directory export (F46, DF140)
+//    91872    Portable snapshot bundles (`zeros3 bundle`)
+//    93811    Delta (thin) snapshot bundles (`zeros3 bundle export -base-snapshot`)
+//    94691    Structured representations: optional tar/SQLite/CAR/Merkle storage (Z3-I0)
+//   114779    Representation-authoritative bodies: pin/representation/delta, closure, revert (Z4-C1)
+//   128885    Global representation-graph optimization: closure cost, search, transitions (B6)
+//   137471    Joint edit histories: one block of edits for a family, composed on read (DF138)
+//   138568    Region-aware similarity discovery: positional fingerprints, posting index, complementary bases (B7)
+//   139707    Cross-format canonical streams: body references, ZIP replay, canonical graph nodes (B8)
+//   141144    Grouped authority records: group log, tombs, seal indexes, compaction (B9)
+//   142381    Reversible executable normalization: ELF/PE parse, Go units, x86 slots, kind 15 (B9)
+//   143836    Verified decoded-window cache (B9)
+//   146609    Deep canonical streams: nested containers, page and block splices, kind 16 (B10)
+//   147954    Windowed and estimated similarity deltas (extracted dcore)
+//   150634    ZN7 model container and ggml quantizers (extracted numcore/qcore) and ZN7 authoritative bodies
+//   158821    Exact Brotli and LZ4 replay (extracted brotliz3/lz4z3): Parquet pages and SST blocks of the hard codecs
+//   165093    Pack protection sets: Reed-Solomon columns, domains, repair (`zeros3 protect`, DF141)
+//   167314    Sparse volumes: typed generation roots, map tree, overlay runs, volume bundles (DF140)
+//   170980    CLI dispatch, HTTP server/startup, and main
+//   191666    Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)
 // =============================================================================
 
 // =============================================================================
@@ -66607,12 +66607,121 @@
 var remoteReadIndexes = struct {
 	sync.Mutex
 	m     map[remoteReadIndexKey]*remoteReadIndex
-	order []remoteReadIndexKey // least recently used first
+	order *remoteReadIndexOrder // least recently used first
 	used  int64
 }{m: map[remoteReadIndexKey]*remoteReadIndex{}}
 
 type remoteReadIndexKey struct{ path, sha string }
 
+// Compact intrusive LRU: positions are stable slot indices, recycled on eviction.
+// Index zero is a sentinel. The entire order, including its map, is reset together.
+type remoteReadIndexNode struct {
+	key        remoteReadIndexKey
+	prev, next int
+}
+type remoteReadIndexOrder struct {
+	small            []remoteReadIndexKey
+	nodes            []remoteReadIndexNode
+	at               map[remoteReadIndexKey]int
+	head, tail, free int
+}
+
+func newRemoteReadIndexOrder() *remoteReadIndexOrder {
+	return &remoteReadIndexOrder{}
+}
+func (o *remoteReadIndexOrder) unlink(i int) {
+	p, n := o.nodes[i].prev, o.nodes[i].next
+	if p != 0 {
+		o.nodes[p].next = n
+	} else {
+		o.head = n
+	}
+	if n != 0 {
+		o.nodes[n].prev = p
+	} else {
+		o.tail = p
+	}
+}
+func (o *remoteReadIndexOrder) back(i int) {
+	o.nodes[i].prev, o.nodes[i].next = o.tail, 0
+	if o.tail != 0 {
+		o.nodes[o.tail].next = i
+	} else {
+		o.head = i
+	}
+	o.tail = i
+}
+func (o *remoteReadIndexOrder) touch(k remoteReadIndexKey) {
+	if o.at == nil {
+		if n := len(o.small); n > 0 && o.small[n-1] == k {
+			return
+		}
+		if i := slices.Index(o.small, k); i >= 0 {
+			o.small = append(slices.Delete(o.small, i, i+1), k)
+		}
+		return
+	}
+	if i, ok := o.at[k]; ok && i != o.tail {
+		o.unlink(i)
+		o.back(i)
+	}
+}
+func (o *remoteReadIndexOrder) count() int {
+	if o.at == nil {
+		return len(o.small)
+	}
+	return len(o.at)
+}
+func (o *remoteReadIndexOrder) add(k remoteReadIndexKey) {
+	if o.at == nil {
+		o.small = append(o.small, k)
+		if len(o.small) <= 32 {
+			return
+		}
+		old := o.small
+		o.small = nil
+		o.nodes = make([]remoteReadIndexNode, 1, len(old)+1)
+		o.at = make(map[remoteReadIndexKey]int, len(old))
+		for _, v := range old {
+			o.add(v)
+		}
+		return
+	}
+	i := o.free
+	if i != 0 {
+		o.free = o.nodes[i].next
+		o.nodes[i] = remoteReadIndexNode{key: k}
+	} else {
+		i = len(o.nodes)
+		o.nodes = append(o.nodes, remoteReadIndexNode{key: k})
+	}
+	o.at[k] = i
+	o.back(i)
+}
+func (o *remoteReadIndexOrder) pop() remoteReadIndexKey {
+	if o.at == nil {
+		k := o.small[0]
+		o.small[0] = remoteReadIndexKey{}
+		o.small = o.small[1:]
+		return k
+	}
+	i := o.head
+	k := o.nodes[i].key
+	o.unlink(i)
+	delete(o.at, k)
+	o.nodes[i] = remoteReadIndexNode{next: o.free}
+	o.free = i
+	if len(o.at) <= 16 {
+		o.small = make([]remoteReadIndexKey, 0, len(o.at))
+		for j := o.head; j != 0; j = o.nodes[j].next {
+			o.small = append(o.small, o.nodes[j].key)
+		}
+		o.nodes, o.at = nil, nil
+		o.head, o.tail, o.free = 0, 0, 0
+	}
+	return k
+}
+
 // readIndex returns the body's verified read index, nil when it has none or
 // it cannot be read intact (partial reads then fall back to whole records).
 func (b *remoteBody) readIndex(path string) *remoteReadIndex {
@@ -66623,8 +66732,8 @@
 	c := &remoteReadIndexes
 	c.Lock()
 	if ri := c.m[k]; ri != nil {
-		if i := slices.Index(c.order, k); i >= 0 {
-			c.order = append(slices.Delete(c.order, i, i+1), k)
+		if c.order != nil {
+			c.order.touch(k)
 		}
 		c.Unlock()
 		return ri
@@ -66654,10 +66763,13 @@
 	if old := c.m[k]; old != nil {
 		return old
 	}
-	c.m[k], c.order, c.used = ri, append(c.order, k), c.used+ri.bytes
-	for c.used > remoteReadIndexCacheBytes && len(c.order) > 1 {
-		v := c.order[0]
-		c.order = c.order[1:]
+	if c.order == nil {
+		c.order = newRemoteReadIndexOrder()
+	}
+	c.m[k], c.used = ri, c.used+ri.bytes
+	c.order.add(k)
+	for c.used > remoteReadIndexCacheBytes && c.order.count() > 1 {
+		v := c.order.pop()
 		c.used -= c.m[v].bytes
 		delete(c.m, v)
 	}
@@ -135530,7 +135642,7 @@
 // from. Do not edit by hand.
 //
 // BEGIN rgProducerSource
-const rgProducerSource = "3ee5712825b8d61e630cb94645ebc09d6cef3566e8b11da6d6c320196553f8dd"
+const rgProducerSource = "1fdde7fb49c836bb16704ba7d1df227e172863b7a35323c23e133f19c91c15c6"
 
 // END rgProducerSource
 
```


## Complete independent evidence

The ZIP below contains the exact original per-study files, including source/tests, native or reference patch if present, and raw measurements. Decode the base64 block, verify SHA-256 31c9b33f2f7e378af367bdab0e83425efab70d407756172d2d46354b814a34cc, then unzip. Use the recorded exact owner pin; this is not consolidated code.

```base64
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
SwUGAAAAAB8AHwC9BwAAwYQAAAAA
```
