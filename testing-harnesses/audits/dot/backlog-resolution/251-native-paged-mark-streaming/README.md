# Stream validated paged manifest rows into mark arrays

**Accepted independently, locally qualified.** Owner DF147 `1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de`, source blob `de6605d6d733d87d1abbf3f839be305e9b36b86d`. Replay source blob `788fd1d094650a50a3baf3f7482e323b87d25916`. No earlier patch is required. DF145 already ships native paged lists; this unit improves their mark allocation rather than implementing another list format.

For manifests whose tree contains at most 65,536 rows, construct the existing compact mark arrays directly from each visited leaf. Every node is read and parsed by the existing traversal, in exactly the same order, with the same node accounting and error handling. The compact arrays contain exactly the same sums and cumulative logical ends as the old expanded-row path. Larger trees and flat manifests retain the existing code paths. No change to persistence, format, reachability policy or data verification.

Testing used two actual newly created DF147 native stores, 32 MiB CLDR and 128 MiB Go ELF source, 24 sequential appends and copied prior roots, sealed packs and reopened stores. In total 25 paged roots per family, 5,700/41,100 rows across roots and 150/600 node occurrences. Existing native mark implementation is preserved as an exact same-binary oracle; every result field matches. Four rotated measurements per lane and shared scan memo / fresh handles. Separate concurrent analyzers use independently owned read handles. Native initial and changed graph live sets match full scans; exact source whole reads, deep verification, normal compiled producer identity and final race test pass.

| Native workload | Wall median stock / stream (ms) | Allocated bytes stock / stream |
|---|---:|---:|
| CLDR fresh handles | 0.926 / 0.689 | 804472 / 583032 |
| ELF fresh handles | 3.770 / 3.510 | 5333016 / 3694616 |
| CLDR shared memo | 0.335 / 0.262 | 542872 / 321432 |
| ELF shared memo | 0.704 / 0.566 | 3574768 / 1936368 |

Exact source patch replay and the normal/race raw receipts are included. These are mark construction costs, not whole-GC or device-throughput claims. This is an individual patch only, not a cumulative integration or full gate claim.

Reproduce with Go 1.27, the exact owner source, native.patch, test files and fixture digests. Set ZEROS3_BACKLOG_251_ROOT to the fixture directory; run TestBacklogMark251Paged and TestDF45ProducerIdentity, then race TestBacklogMark251Paged.


## Independent native patch

```diff
--- a/zeros3.go
+++ b/zeros3.go
@@ -123,48 +123,48 @@
 //    43186    CopyObject
 //    43499    Multipart upload
 //    45515    Stats and reachability scanning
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
+//    50379    Verify
+//    51261    Store locking and safe offline GC
+//    51609    Offline compaction (`zeros3 compact`)
+//    53384    Pack reclamation and repacking (`zeros3 repack`)
+//    55748    Reconstruction-ordered pack layout: co-access probes, anchors, estimator (B5)
+//    56208    Online maintenance: epochs, pins, live GC and repack (B4)
+//    60864    Optimization scheduling: dirty families, bounded slices (DF27)
+//    61523    Physical tiers: status and pack movement (`zeros3 tier`)
+//    62435    Content-aware tier policy and rebalance (`zeros3 tier policy|rebalance`)
+//    63699    Remote pack bodies: index stubs, read indexes, ranged-GET and disk page caches, offload/recall/collect (`zeros3 remote`)
+//    68169    Managed remote repository: registry, protected backup roots, owner fence, backup create/verify/release/restore (DF38)
+//    71488    Planned store handoff: seal, verified move, one-way commit (`zeros3 handoff`, DF142)
+//    72693    Streaming object reads (full and ranged GET), verified chunk cache, pipelining
+//    73693    Delta sync client, credentials, and parallel transfer
+//    78508    Bulk logical-chunk transport (v2)
+//    79449    Recursive directory sync
+//    80414    Remote replication (`zeros3 replicate`)
+//    81796    Peer-assisted corruption repair (`zeros3 repair`)
+//    82782    Namespace (prefix/bucket) replication
+//    85713    Copy-on-write namespace fork (`zeros3 fork`)
+//    85921    Snapshots and restore
+//    88600    Structural diff and inspect (introspection)
+//    89168    Pinned file view of a snapshot: ranged reads and directory export (F46, DF140)
+//    91805    Portable snapshot bundles (`zeros3 bundle`)
+//    93744    Delta (thin) snapshot bundles (`zeros3 bundle export -base-snapshot`)
+//    94624    Structured representations: optional tar/SQLite/CAR/Merkle storage (Z3-I0)
+//   114712    Representation-authoritative bodies: pin/representation/delta, closure, revert (Z4-C1)
+//   128818    Global representation-graph optimization: closure cost, search, transitions (B6)
+//   137404    Joint edit histories: one block of edits for a family, composed on read (DF138)
+//   138501    Region-aware similarity discovery: positional fingerprints, posting index, complementary bases (B7)
+//   139640    Cross-format canonical streams: body references, ZIP replay, canonical graph nodes (B8)
+//   141077    Grouped authority records: group log, tombs, seal indexes, compaction (B9)
+//   142314    Reversible executable normalization: ELF/PE parse, Go units, x86 slots, kind 15 (B9)
+//   143769    Verified decoded-window cache (B9)
+//   146542    Deep canonical streams: nested containers, page and block splices, kind 16 (B10)
+//   147887    Windowed and estimated similarity deltas (extracted dcore)
+//   150567    ZN7 model container and ggml quantizers (extracted numcore/qcore) and ZN7 authoritative bodies
+//   158754    Exact Brotli and LZ4 replay (extracted brotliz3/lz4z3): Parquet pages and SST blocks of the hard codecs
+//   165026    Pack protection sets: Reed-Solomon columns, domains, repair (`zeros3 protect`, DF141)
+//   167247    Sparse volumes: typed generation roots, map tree, overlay runs, volume bundles (DF140)
+//   170913    CLI dispatch, HTTP server/startup, and main
+//   191599    Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)
 // =============================================================================
 
 // =============================================================================
@@ -48801,20 +48801,63 @@
 		// field is materialized; the object digest is the only one the scan keeps.
 		var obj []byte
 		var lost []graphRef
-		bm, rows, err := expandManifest(data, false, false, &obj, s.listNodeStored(h), func(r *listRef, _ []byte, err error) {
+		visit := func(r *listRef, _ []byte, err error) {
 			ref := graphRef{sum: r.sum, n: int64(r.n)}
 			m.nodes = append(m.nodes, ref)
 			if err != nil {
 				lost = append(lost, ref)
 				bad(fmt.Sprintf("chunk list node %x: %v", r.sum, err))
 			}
-		})
+		}
+		var bm manifestV1
+		var rows []byte
+		var err error
+		paged := isPagedManifest(data)
+		if paged {
+			// The mark needs only its final compact digest/end arrays.
+			// Walk and validate every stored node just as expandManifest
+			// does, but copy each checked leaf directly into those arrays.
+			bm, rows, err = decodePagedManifest(data, false, false, &obj)
+			if err == nil && bm.pages.list.rows > 1<<16 {
+				// Keep the existing incremental-growth path for longer
+				// claims and its exact post-walk retained-array accounting.
+				paged = false
+				bm, rows, err = expandManifest(data, false, false, &obj, s.listNodeStored(h), visit)
+			} else if err == nil {
+				l := &bm.pages.list
+				n := int(l.rows) + len(rows)/manifestBinChunk
+				m.sums, m.ends = make([]byte, 0, 32*n), make([]int64, 0, n)
+				var end int64
+				take := func(rows []byte) {
+					for len(rows) > 0 {
+						m.sums = append(m.sums, rows[:32]...)
+						end += int64(binary.LittleEndian.Uint32(rows[32:]))
+						m.ends = append(m.ends, end)
+						rows = rows[manifestBinChunk:]
+					}
+				}
+				err = listWalk(l, 0, 0, l.bytes, s.listNodeStored(h), func(r *listRef, node, leaf []byte, _ int64, err error) {
+					visit(r, node, err)
+					if err == nil && r.level == 0 {
+						take(leaf)
+					}
+				})
+				if err == nil {
+					take(rows)
+					bm.pages = nil
+				}
+			}
+		} else {
+			bm, rows, err = expandManifest(data, false, false, &obj, s.listNodeStored(h), visit)
+		}
 		if len(lost) > 0 {
 			m.nodes = lost
+			m.sums, m.ends = nil, nil
 			return m
 		}
 		if err != nil {
 			m.nodes = nil
+			m.sums, m.ends = nil, nil
 			bad("manifest binary does not parse: " + err.Error())
 			return m
 		}
@@ -48822,14 +48865,16 @@
 			var h [2 * sha256.Size]byte
 			bm.ObjectSHA256 = string(hex.AppendEncode(h[:0], obj))
 		}
-		n := len(rows) / manifestBinChunk
-		m.sums, m.ends = make([]byte, 32*n), make([]int64, n)
-		var end int64
-		for i := range n {
-			row := rows[i*manifestBinChunk:]
-			copy(m.sums[i*32:], row[:32])
-			end += int64(binary.LittleEndian.Uint32(row[32:]))
-			m.ends[i] = end
+		if !paged {
+			n := len(rows) / manifestBinChunk
+			m.sums, m.ends = make([]byte, 32*n), make([]int64, n)
+			var end int64
+			for i := range n {
+				row := rows[i*manifestBinChunk:]
+				copy(m.sums[i*32:], row[:32])
+				end += int64(binary.LittleEndian.Uint32(row[32:]))
+				m.ends[i] = end
+			}
 		}
 		man, fast = bm, true
 	} else if pre, post, sums, ends, ok := scanCanonicalChunks(data); ok {
@@ -135530,7 +135575,7 @@
 // from. Do not edit by hand.
 //
 // BEGIN rgProducerSource
-const rgProducerSource = "3ee5712825b8d61e630cb94645ebc09d6cef3566e8b11da6d6c320196553f8dd"
+const rgProducerSource = "bc29c836bab2de5cbdc420cd1966f7fe26964d581328e406240d8ae88482c65f"
 
 // END rgProducerSource
 
```


## Complete independent evidence

The ZIP below contains the exact original per-study files, including source/tests, native or reference patch if present, and raw measurements. Decode the base64 block, verify SHA-256 4ea00e1a1bfdd97f4a5ffb54c1c793675c76d178c59bc860ad122fc8815fbd0d, then unzip. Use the recorded exact owner pin; this is not consolidated code.

```base64
UEsDBBQAAAAIAK97mV0waNrxMAUAAI8JAAAJAAAAUkVBRE1FLm1kdVZdb9s2FH33r7jAXrbCcfRh
yfL61I+kGJY2RVpgwF4aWryyiVCiSkp2PeTH71zKSZMMAxLBpng/eO45h/6FvgyeVUt7ZY1WA2vq
1RbPVnWm4TCQd4dAphsclvwdKe/VMcxmr169qWvuJcB0mnvGoxvscU7W1craI30fkbIxrBevXtH1
oWNP7y/T5Ypu06Zec9qsKlZVw1wljU55qWvdlFmTFKXWVZJmmm/nFNzoa6aNdRu61VyWSaFLvcpz
Xa10qjabJm+qfL3hPCl4vcnLTVXq2wXdcG/V8Xn4qqpQSCfrZVkkCn/5RiF8tawyzrN8g4xZsU5L
hH9yxMpbg557NdQ7MoE8fx+Nx3HiMQpSFsBp1NiZPlCnBrPnE3jWhCG8pmGHsLEzA5m2927PAUts
/AlJK0gNxnXkFdY9XqpOtlpugaXptqQ6F99IQmqcb9WwmM0unX+cT6DDzgUmTJGpdt2gTBdIDdQ6
hJTFvMjLOMO5vA2DH+tBuiD+gZxSo3Ztr7D4ZLykcdAa06TGuxZQAIG9CUambVk1C7rYsz9S5zRP
0CiNXoU7PmDP5vi8xOAV9gdl5yALllXMLVuCapmc1+zndDDD7udizK3q2o0PUGhi73F0oKQtlhb0
dceP7Z86P0Hw3yJhbENMUo/taKdpWbc1ICuBvHgXp0POos6PHjtZnwE4IcBuQVfKb2VEgHlK01gB
+XEKnmPZF8hqjuEhMqpG41tMylEPMLCHu5rnp7HOBUTs2BhrhiP1zpr6CGQIolQE9CCliS0gwFee
CowC9nBwwGmA2qjjA45cI5NMalLbiZhhcJ5Bgjyjj+Ytvbt6fxOPkWZVXPjg6OLq8iSYOWVLCuC7
0BB5Vd9PEAl8rjfiEt6gOe/cgKSBlY3OUd9Nmzw7RGBpKrugPwCNG5AqK04aiaGCBDWqNWIcxXyV
JOfLdJ4myWQ7qvYuhNPW2G2RnJd4G8nh6nr0XkBEgYsH0E/njWx+1NIkMzC1Rzfs96ivJONEk0iQ
s43plBfIVW35NXFkOLaPFtIzbMUTYQVS7BIooashwtyyCqOPZabzWNVx7DbslBcMahRquXV0Dj1x
2E0MlkRfGIpBFqHtdBgQuVP2+A8YIuN9bq7kDgJqlNtjjk/TgQ18Js5KZhSZpmnrVb+Decj8Gd3F
A1AzWhubgkWdzj/ZJJzEcsyOmWrm/hnv5kAdTLVRcSbO2zs91jixkfaEtlEYwNHC0pBwkAukVyGA
s/cPjR6cv7MOJ7inv+CBQEYbAASm1HdAKEz30a9t+A073kwmGT0F2V7uup/dn52dyf/v0wNlIrWf
4Yw8yWKdlYhLFmW1xvcqWS5XGRaKKk+gCQkU/r+MyxerVYJt+aJIE3wv8jxPUsmUl7hH8Omx5Gna
cdBSMM+LWDArMwlcZlUsmGfp8knBl1GrZBmjirKU8sVquSorrKTrvMzx6X42u3g6s+l68tN1J/CL
A02DOo8z8OqA1zWbXjTkhSi1HbXcY7BPMEzWoloe7wfRSo3rI8jIh4kWZx/eRTfivan5bNh5N253
/ThQbZVpgySDvEwUFThr9kaLI03tuU70LbnUU/vFrwoGRWM95I683EY1SE5wBrf4RLHpboBHpYts
NT+5rKDg4u+KB9eatL+IRecT+xpjHwzb/BigU9xtW3FsEd9Af1/cXH/Jv7198+7Pq+sP37Ii/XZz
ff1VTFqK/IyR+9D542vyY0fiv29hdrg/PgI5RH2OniZl5N37y2Xx+SSOP07aiF13ky7+J34x+xdQ
SwMEFAAAAAgAr3uZXRLNSn4EAAAAAgAAAAoAAABidWlsZC5leGl0M+ACAFBLAwQUAAAACACve5ld
AAAAAAIAAAAAAAAACQAAAGJ1aWxkLnR4dAMAUEsDBBQAAAAIAK97mV1db4dpowAAAN8AAAAPAAAA
Zml4dHVyZXMuc2hhMjU2Dc5NasNADEDhfU7hCxhLlizNHEd/UwohLuMUSk5fr9/ieyO0hlXsNEJT
kqJXDldJIxgqR4fk3cZuQsiWDH5oJQtWtqhYlu/XV13vxluc8+f32mbZc41nzjVmrnG+wt6Pkqg6
8rYcGnMQKscNhpt1bea4a+MeLg0BHdBA/SChGE6Iuiz1V4rbENghDZh6shXcGVA9Rbwz2XBr99XI
7VPzvOjxD1BLAwQUAAAACACve5ldEs1KfgQAAAACAAAAFAAAAGlkZW50aXR5LXVwZGF0ZS5leGl0
M+ACAFBLAwQUAAAACACve5ld7a735i0DAABgIAAAEwAAAGlkZW50aXR5LXVwZGF0ZS50eHTtml9P
2zAQwN/5FPeYSm3X1k6apOOBUdjYJlZR2KQhhBzH6aKmceW4GgX1u++StBCg3WgFTEBekup8/3yO
f+co3d7ehqOTQwA4Fonu7lOzp6Q/4UId+CLWoZ5u4RhcCiUTcu4xPozk4Dycj51rNKoPpNuktgs/
XTBJC3zBI6aYDmWcVMEPB6gDVRAJZ2ORwGkYa6ECxsVVVzA/CmNhVMDw579BhyNRP8ZLFeQQPCmj
Sge6MtN6X+O/WAyJVhOur2Yd2FMKxUIpqTrwnUUTYQzFFFg8raSXWT01hGeNiAqFgB/ZODG4vgAu
UXah67v5HeOfnnlTjTEzXxjxIA6kocPUOM1Ow4iFcT3mh5MRl0p0j6dj1E7Cy2xCFq2izyhZ/L7J
/AjndSziRKplgauQh0CLIFgY+7hCeTrzqc3qaeKvYR5pNq9hHjdeCrNJhTvaGMMi92sfmHGcu0X7
+ZRyJzu64OCHCrW4tl9ulOkUbHgkE9waHYgxfeNe4Wb1TGEdg1R+9nDO9F1oOis4wzyrHXAqHGaa
ZuCYBe6sEeGzC6RNlkewLOIHnm0RFngObWwY4dAFSi1nDVh+iCQf9vFpwwqiNH2uEqHTshaF/cnI
8K6XM793IJT5KmbPEVrBo7tFBXhTYH+GgJmsEHIvVUUTdBHGgyyhWzToRQiowmaeuz6JQ23MGeMz
ze6SJR2/w5R/ECFVuU+h0IdT0ppv7eVIWnjK+Jo9XwWjfDzF30pcPVmk/pziD+HqfdeVfGw9Nw/B
c7rtHrzpXiTLP7nQXkFBx245vt3iVtDwBSHBZqDdx0MppbQEbQnaRwNteagvD/VPd6gv23jZxl9a
G+9hG7dXNFnWoEI4Dd90LK8pbvXx/9hWNlvUNUryzQW7ScqSFEqyi6/VxFxeEhvLEZgtyjkLmjaz
NjvtfcXXakKb5WmvPO2Vr9VlP36z/fgIm4+1nIImtb0mcYhoNgJqC28z0H4pQVuCtgRtCdo3Dtq9
v3yLsttts91omw4NCCF0Q9J2nzRC23FBDRbf/HFBEnhXFMiJ4gKU+I2F1yLeqtVq0Nvp992V/xcA
w67bJKlspWpbfwBQSwMEFAAAAAgAr3uZXRLNSn4EAAAAAgAAABsAAABuYXJyb3ctaWRlbnRpdHkt
dXBkYXRlLmV4aXQz4AIAUEsDBBQAAAAIAK97mV2glXBzJwMAAGAgAAAaAAAAbmFycm93LWlkZW50
aXR5LXVwZGF0ZS50eHTtWt9P2zAQfuevuMdUKlnbOD87HhiFjW1iFS2bNDQhx3G6iDSuHFejoP7v
OzctBGg3ymAIyEsS2Xf3ne/6fY6cbm1tweHRAQD0ea46e8TuShGNGZf7Ec9UoiYbOAfnXIrcOgkp
O03F4CSZz50odDIHImgSL4CPAViuBRFnKZVUJSLL6xAlA7QBx7GiOPQci8ahTxp2HXjO6IjncPzj
7gg7iGDZyxE8vxHFdoswRuOmR537IXwJwGuuWANtEM4RxfadsMmtuISQZIrLmDJ+0eE0SpOMGzUw
ovkzqGTIzT5e6iBOIRQirbWhI2ZWbzfZT5pBruSYqYtpG3alxGEupZBt+ErTMTdO+QRoNqnpy9RE
A7gCPESQbWWMcJnhRGmEONbTDsEMMv1U18GKgLWpWdivUZJOAE2/taLormu7Ddf2SWxZFgnvV/QP
Abj+cgDfa/mR12JO3Ii4da3mawB0EcAjVVdLJfkegG2t6OpTlUA7whMW/T0d5QZTZ8AEjp0pc6e4
I/6iDUW927CfxcJQiXbW2SkY0iQzM3YwHjIheac/GaF1npzzomt1jJnmi+erzHXf+jzLhVwGXIcC
otR+bBJ2qEhnvrSpqRN/CevQ2byEdVxF+WdKlwJ8k4nil/7LnWY2JR+Wihyp0YYM0zduFW5qzgzW
cdDja+jM5wCIRZprCM27VLDTHnYK0XFU9yTnSqdUHuyNh0Z4WYri3oZEFBWY9QC94MHDogG8KlH8
D4CzsRLkrjZFFwyRZINZQteY1E2R3CUizEMfZYky5vyMqKI3Wannb/DxL2zSJrcZnERwbLXmtFhO
50WkmTbNfl8lp2JeS8dKqj8aUm+ugHfRpNuha8XcemHuIm2adncm3bPUwd1Hf4s+QKUljl8pbaW0
ldJWSvtqlfYwAM9ZroI28cKm5Vu82YiJx+8ptJ+qV9pKaCuhrYT2lQvtXoCCSkilg5UOPpgOVkew
1RHs4x3BVrtstcs+t12294eDIxo6bswI96lt27F/j6/qrh+AHCy++WO5cnhTHhBjyThI/gvLoni2
sbm5Cd3tHia16v8CYLhmy81rG9ps4zdQSwMEFAAAAAgAr3uZXYY/1+1aDQAAICkAAAwAAABuYXRp
dmUucGF0Y2jFWvtz01YW/jn5K24zU8ZGfuktu80OBQJll0KWsO0MDLPV4zpWI0uuHkkMy/++3zlX
V7YhLQGSNgOxLN177nl+53x2hsOhCMdvZVlU9ui02DcMQ0Rb7+/dE0PTsgdOIIz29d69fTEeC/w4
thl4dPGgWK2fR7/JuN48cqZTuvipyep0FZa1aFZZESbdAtc1Xbo4qcO6EmGeiFKG8SKM0iyt16KK
wzxP89P9oVrvTmzboYufZZnO191t0zI9JaYopciK+AybWFwVzqUo5vMszaV4/GCzw/VY0PP2UVws
V2Fcp0Uuer8qy/W9X/vdLtu22Z7jMD6DpnEWLkPeozTHaj64k6BubQlw/YlNFy9kXORVXTZ85LAo
E1nKRNBqkYXroqlnOH4YxrGsKrEqi0hWA5wSL4oSF7KqU5xclKJ3391I90yPpT/P2aZlmOa1zLFL
zoRcFfECW1dpjt9Zek7u2NIbkpxOkjcJTDb0+QoHpW+VkVW8kEkD0aczkaQl4jMPlwgUqRYVTZ7A
gipLobLoPXxk+RtxpuMH7LfFukrjMBN1KstqJiqEvVFxZx2WxblcyrzeeJAWbvznWfZ0onKNLKuH
4UWIgNMisSpw9Lq1KAozMntXTrvkf93jLcG25zoqMMuilkqbqEhg20yksOwSujYRDEV+JuoOmV2G
+alMho+PXvLBSVqdYe8p8glZTAso9ZDwYyRLmGXjuMgyFMh2htB5W4oEpsWK/BTmkJO0CyhIRZUi
4usZrk9T5M56QIlRQxyWRVC4WYmyKGo69SKHuXMJGwf6UQzNazk+58qBPpkMK4nXimsGAbODTgvf
dBzOpGP4Kaew8qIFbIRBiJsMs4FgUSmeUthwaC6HF+GaymaZbpnY7vp1IB4+Mh1rc4jlOYGqWqi2
pMIpGD7Yx8iheZNlKp7sZQEv97dOjRdNfqYcTWm9ksjMLazw7Vb8Q5nVoajWeSxiJGteD8gXCS7S
MOOqouwrER6JxMRZ1VyWnZTAUTV1v8lQmsUppe9QHc1rVwVQrXe+ZdbUmbSpFDdlRYWGYoFZiB1r
oRcGE9ubbuUcQoz0DHcxSN/cSpHA9F2TgyNlOQyrCslA7ijKslnxbqrotNyFoXSrjALLt326eBYu
ZYVcR/xXpZynl+Ooic9k3d9Wptvlel6ggX4I1LooU6iddzLmRXm2OZTebR3pBr6C6DxcVYuiQ3vO
rG5V4LptPyBobBAUOG8+57UArhXXDlANJ9A1tNucMEVrYreknLLzNJPiPJUXqEGB+LfnznQ2qSRT
VavDIy9VOB85nsrWSSd+avoeQ88xVoQRZGuJIgL0ZQR62nR1Y2P8FIGeblKxVy/SvP/J/VqbYYRC
HerVW1Id159uO4uNQhwrpDZHDthVcEYQ4obl+OTfTxGx8YMfXox/kuUZ2QCzCa56r+zhk85Y03Q8
z1epuS1vGDY1GlBK75DWGh/RUsa7B48TMhR1lhUV9CLURNnCsa+c4QOzO8YKfJ9D9jgrAMkfaD88
LcPVgi3QLWimJSLbK9QxcKiMFwNViSmbjD7mdQfYvu2yi/5ZIGmETIBLi5SMZsWBWCKiaYFShB5W
lLVIFu5rwFeaAIoKfuWiAvADJs0NTuLScT3lp1P2D7ejCvpmYUkDDBpCDHAk1Gb8VrGYA6ZkuSqh
E3VkmELgx01FnZlxFwyRkRR7ssnfnDl1p1wjD5Ar1RAKYxIADOZFzq21YjSFdQjPGloDzKgP4KBX
T465rkOyrFuvvJwXCZ+zsc0xJ7bFwSmLZgUf6OCTUIBNgiNO6RGhIkJQLKk9UmfYtMftqer+dCPa
sjTywTdVGnGyAy5VYeVkUtaF/Ojpo/HxEUF0hUx6XIgmT8lvlxg7q4z7HaauRGCS3DnE9q3NrEgN
I4HamFGGF1hdXKjOsbvFc6a+qlO5usqluWyhFsHBhEWjGHd7QhGVSNWKByCtkgf55qauMAY57NNf
WAVyKla10xy12a3MoQpCROQlkptbfAKny06UO3EtFvXqmY8GjOUbtVjq6ekyE783IdocYGVHUt4s
Sdb4d5bIq0nKVdXdHRf4Ew7Z0SVkiPsYPLKUdz595bRZtX1ExAve2uPsrfPW7s8wMpe/N7JmfynY
PTl5qZxWUfnVC5ovSnIu4tSdi4gEZjdyt/MOD6OyRkBeSMTzpMiKJW5huGqWNN0mBY2+PKztNsJ2
fzuKbIDI860JO/OEs0yckyRCiHpNmX8q4VTVmNsBaxmuADqSph5kMNleNnSg2rhB9J0eYvqToO2g
T58QNKzCmtDrx5cvj2FPCUljTMRl3azUVEJW6L1T01UT6kOiHYT1VdGUMSmJcsT0Q7nYRMg+rS4z
BTX1sbQwAZS2iWlNFJTZ/X2jo1aqm7TUyuiolWdej1p1OzyVKdejVkZHrQLni6iV0VErNe7dLLXS
0j1rEnwdtTI6atUyz6+jVlqc6bZTz5dSKy3Icmz3RqmV0VGr6fRvpVZGR61U1/l7qJXRUasguDVq
ZXTUamrfArUyOmqlxH8ZtdJSAlfV1KepldFRK2f6p9TK0NTKMZ3PoVZGR62m3pdRK6OjVoF1fWql
d7m+aX82teo2Ty3zj6mVXhV4k8nnUiujo1aqb90wtTI0tQom7udSK73X9h3n5qiVlup4ana8QWpl
aGrlm9YtUitDU6vADG6FWhmaWrUfc9w0tdLygQ7mX0Wt9JlTz5ncJrUyOmrl+zdMrbRoy9bIdwvU
yuiolTe9JrXSWzxXMZ8bp1ZGR60C/yupldFRK/Xpxy1TK6OjVmqy/6uoVXuu504s7/aoldFRK8e/
RWplaGo1bTvoZ1Aro6NW+uO5m6VW9C3X4U3+7ItbkEnf7mEmnZgDqG6oK8/mb/j29nAaCjzDiFAJ
KqQyJfiQyXecVe1QmaRIvJqW8M08WzP+0xv6Bk+coearEYk7D0vaJF6/ida11HfQeGrcYrh8Ief7
w729aIkUKy6IkJWlmB1Sx4anMbqnc5zVS0JqgnNMmbJ7uQPJgMlRhjb0DKnOlDXpLTDZzps87pXi
Lj3CCQPx31YFJR//i7Iv3u0bUChFM6ETr7sHRuyhF9AWbcG7qlkieUZ4GYicaE7tOb1ylPff8/Ll
SDWFQxGuVjJPeu0NKqt5n5ekcz7lm0ORp1l7yh47qtuUcaPuduxFYdKbL+vRCbe/ee9AzdKkPzch
8e3lTHx7fjDQmuGAvtr7nnz+vk/2v2cnICrREhFX7v7Z1DcpJjp67a3OGXRjxcwKrkirY7rcCRjL
h2FqEXubEuzlggg1BtwckFOp/OGBIaWO3ja6NsnGksqtLMM1Eqrd/0sI/kBleI7cTKgmqfetFbNK
lOm/NXACQH83jbSEpGCi3aDZYwAX9BU0OJDEvJ4IkLl5O8eSXnldILExuexosZuuh20//NgDV6Us
e0XH+1DF+84duH/EgM7pPGK//0OY33+Pxqc8R4r/i7op1Zm8TPWoA1ziESfDlFdc1Au4G79o+soK
Go66zQC7dKkaBrlbcvuhkQlcM6MPYbjlJUM2VIRxXDQ5naFMbkN9qExRtz50w9cVLVei8s57IbFa
7DqpdUNG6XZnx13qQc55mNe9jN3XFwaCmff4eqxT+36aP6AyUVuWVBjUhEbIM6rPZXgme7rsJwNh
W3fz/kDf5rrm+7nSUxUEMyo8UbdqrN3gyaZ++tqAPY6N1gxRnnRPWoW2gUIpSEtfz2zrzWg06uvF
dLBx2KJNhOop1yPQkjqTR3mShvnoP3hkW3zOa9uaven3N+e0Bnfn0PsB2dKtYd0P1dEfum/2pl31
Xr22LyoNKCRUpL2MfYV/2Yg8UF0XramEB6oSdSz+K1rnf4jfey2E90q9j2CuffJRlZWjDGCR0Z0t
r1PIenRc/wOr2vdX5qHaxTFsb+icFLxu2zH8u03qd1ciyE2VDjcc6Ev5RQ1D59duG6InrMZHBQDF
B6y9anPgwrlY0hst+KMutZGqjf5zodS2DnQ+CZW2jMgIX624yUwcoHhx0uiIIt1ru9auOu0cY1kD
MCCaYzx3ALBUcwwX5kK8tsRdUS1Cy/VGJ5hjujGEYqX+eOnkxx/wFEqCmgDsegt5OfqBi+IoJ1Dv
LV7PJm8GNMYoNbh3MtZsangsPsKX4afQ5Upooe+3P0SVoUKMlI7kT1xEDtcPVYXyTarQ9O4VNUqL
qMW1OIJFBAOceYwmfNrn4IiGkWGHIa/TN5S+edI2+2+2u/2n3WTsfamfjCvh9wpPGXvXcRWv+nNf
GXtf5ixj72pvqZriX1CI6pzHPYKGumwoTzd9cEWf/azURzXsLIXXxRlZRVP3A82x2aBKDWDf0YJ3
6g/6bNe1JwNfGHTlu7hq/6hvXhbLkXhYcP3xBzvRmj9qHtFjXnL/6PGTZ6I8PS6LpIllecKEaX/I
X718dB82HNhSur5pBZYbBYlnSs+exNHU8RxXRvFkmnixnNuu58kgMs0k9HDDtibm1IOW8yBJDvaN
PxYexdY0DmwvCiMrkW4cJbFjTeIE2725P5eWN/WcxA1M2wqkM/EsZ5IEoQwCJ7Biz50ftMTq6NnD
j40S+/8HUEsDBBQAAAAIAK97mV0SzUp+BAAAAAIAAAAKAAAAcGFuZWwuZXhpdDPgAgBQSwMEFAAA
AAgAr3uZXcOxHi6MBQAApDMAAAkAAABwYW5lbC50eHTtWt1u2zYUvs9T8NIGYo7/Ip35om3ard3W
BUm6ASsGg5aoRIgsBZK8Ni3yWHuBPdmObKeRUzmWUytAW934hzrnfB/PIQ8/OhmNRuj4zWuE0KnL
i6fWv4jTs99sdsEkPbJnLtgbbbL4IXM2HvhxkA38LBj4aeLbYg/s0QeXpTkfTxY+4+nCaVxAHHyW
DqlgQxTaaRRfjepioCiJisjG48kVuIw4l1IIzpD1ixmMZmla5CMmUZa+y0fSIwQlaeDGqe/Psswl
PvhQSRox8ej9TDJ3OSIoL+DhdBTaOHcoP7eZC5Zfbim8s3E80oZgreR//+YIvqb+SBMhPLZ7KkU2
u5+J4gZzT90ykZoTvjsmtDETaTgmWrbPpEF5KMGCidbKw5pToVgYw4mYtk1lY320ZFgyr7X68MZM
PFizgqv2mWwuj1EEG8Pa38grVOYZurt9iIKkVLePYLrtllJHhAqBOdO3RDijou2OUkeEGYY5pe0T
2Vgb6gnseaK12rDGTDjVWFXXa1tMNheHY0VEa8XhjYlwirk27RPZXBsJTBR9SG0YUfczOcvs5fko
cHFhkXsPAmkcR/+4sX8+Sy5AIwlZHZ3aJAohcimeGsi7BbdtBd3C9I6Eo1ww6nlM12s4QWmdiFNk
axG3RG8k2xaoixLhkpzSn05jyTknVO0Cfs2xV0EX2BCqxa0W4MoI9UXotDk6xwANp0wb6M1STwwR
bIepZ1tWnnBPtAG/OfcMJi8kkzvMPd+m8nCAadoKetPUw9JrY9OtacoVdAWyl1V1FZee8JTe9Zav
BZfUYK8KTg1X/IvAaWNwuHZgTVQr4A3yrhkoa7rLvLPm6B6Tq5fRHaJvrjphWFC9y8TzxuCKls1G
tgK+Oe9GE0zYg9Je1UBL8PtVjxBmreoZDAbo6MnJyXCd6kE9gZnI+3NmG61rfwJDPYKVahxiOace
x1KD06ouO3wh5FGWBjPfZS8DlxRRcVWXtGj5rCLJ9BAdD5FWKHB+bDNbRGmS76MgOgMTJIWeUG64
oyQU2k32kct9e+ly9Pbv5gC/DpHggtZDVEJGSeGy0Pru41Oo/sVJ9MH1+qARiwN07HJX9PoHqDp4
Mpv2JsCkVI/95fsBilL8ZxZBpGs890I7DwsGlaCHzgZxlJTuvWD5GRXR1OFTeNlH6QWapGkMIIfp
3OrHgX9uk3JXzPzi4/UBep5lMOyyLM0O0B82nrnehbtCNrnqly/XuHR8XEQweFzA+VgF8nlpCi4Q
IkrO5oTSKqWj2EZJ7/JTmZah38CFoheVdrDALGz8lefXuHxeiXIMk6kE6SULTzBeOPTLNWSDOx5P
ACJAbzmbu+2jmwCQiDAsbZWAWDeRIMpyfVWcFs+V2F/BeVI8BlJp8TlO09D9xbPtwqzJ68p8y23X
eNPNRzdUbm5T8fHjNHflZk/c+6JcyjdMbxzmBts4lONb9MGjIfK0qG+DlgjnDAmkURPqeFjbFh99
4z+sqFuk5K8hkpxtcTJ8B932J3uZ9/ziPQKhUMAKw88W758twAP0MgnTXjHvdyW7Ak2hK+LEfz2b
+mnmDk+vLsE6X+7Usgn4aZzffL5lXtbt1CU5tNwa4H1ULFvqp/JDkaBCd5prSfxbmEfJ5luYx22U
Xfbpr7L1grKmZk2fsRPlhb5wxkopQyMfJnJfQCcTQnQitxO5OxO53UnQnQTtnQTdFaq7Qn1t5/jv
Q6Qp765QlZQ8v0faaM+THvGkESHnXDzw97uf4d5q6gGMZibQzFchCRxfyfkWAM+GiHO5ZgpQ0VAy
4fs2pNqqhyH80v0E2amz7ifI7vz8zs/Pw9YPi1fQy701J7RSPAgnWnEbTowgD7xpv4ZeLpTpennX
y7te3vXyb62Xr/4vQN2f9lFPYiPz/l5ptvc/UEsDBBQAAAAIAK97mV0SzUp+BAAAAAIAAAAPAAAA
cmFjZS1idWlsZC5leGl0M+ACAFBLAwQUAAAACACve5ldAAAAAAIAAAAAAAAADgAAAHJhY2UtYnVp
bGQudHh0AwBQSwMEFAAAAAgAr3uZXRLNSn4EAAAAAgAAAA8AAAByYWNlLXBhbmVsLmV4aXQz4AIA
UEsDBBQAAAAIAK97mV0WEPLMvwIAAKwTAAAOAAAAcmFjZS1wYW5lbC50eHS1mEtT2zAUhff8Ci3p
IqruQy9mvGj37TClXWeMY0IGJ2Zsp5T++iokA4YmsQLW0rak8/ke6fqMsywTP359F0L8LNvua17c
VfX8W97coYbLfF7OzrKhEZ+bMq8mRTVrJkUzmxT1qsi7szBe/C2buqXp9XbOdLmdNO3COnJeXwDT
hbjJl4vqMdu3hlisFt0ir6bXj2FKRqQ1M6HIi24d7jZ13bUZatHUD22mrVJiVc/KaV0U66YpV0WY
A1pFkVg8TtKU95kSbRceLrObvGpL0d7mTTnbXbwgPORVlYGTSiul3LIV4bouMqeYLY7P0jXr4ygs
NVgw8EyiHSl2o5FANAlJMIZegxCODzJsj5bkNSlI5Q7GowR7mIxLTjLojpVsDBtKZQ+dsE+YtOvV
JBXJsDte+nCMLSU/xq9Qnir0/5YFbV3v9DC61A1lHwhJBx60eQYhDH0c0/aTfSAsQTmtKTlIlDfG
oUvlDUaTkCQymmxykiFzUAZvDPtU5lA8iAbWaJKDDHoD0ik0Ht/hDaI5TjJv8vvbbFZWXS7KPyEf
TavF73Ja3K5XdyEise7fXearxU1YeZOdItLdlu3UPLcd+ibBATGCtej2RzgG2JfhjDo5w+3Uo1Lb
VnW7WUiq0GV7PUUThZxgxtA/8N3ryYfUyNrCS48n49l8SB3i1VGFzm6xf2bHk48oPlgJHIIqj1h8
PMV8lF5pizaFfoT5RiryzoxYfTpJ3bHyLoV6TO2NROuMhRQH70Bn7r+9ksp76tVeW7bGjX3s94uD
ZKcJX5oOBBT6kDrEqytplbG9yDCielTldYiTikcsPZ4mb7SDJPJRtfce/Zi1p5PULUHvH8WI6sOl
J5LeKOB3lb4fiHbyxyMQsz8YgSaTibj8cnV1cSgCiXOg8G1qPz2hDQ7f+z9MnG8+L9FL7F7qPJiE
G+HN6LN/UEsDBBQAAAAIAK97mV1INwB6QQAAAEEAAAAKAAAAcmVwbGF5LnR4dCtILEnOyMxLV0jL
zElVqEotyi821kvP5zK3sEhLMUwxsDQxMzVIBCLjpMQ04zRzEwujVGMj4yQL8xQjU0tDMy4AUEsD
BBQAAAAIAK97mV3OHmy3AiAAAItqAAAfAAAAemVyb3MzX2JhY2tsb2dfaWRlbnRpdHlfdGVzdC5n
b608a3fTSJafk19ReE86EhgBM939wcCckw6hhzM0MITunVnj00fRIxa2JaOSHbsz/u97H/WU5Dj0
Lh+CJdXj1n0/qmoZJ7P4OhOLuCiPj588Ea9ef//DSDTTTCzncfk4iRP8WVfpKslqUaRZ2RTNVlyv
4jqNRJp//8NZGc+3f2QiqRbLVZPJocirWmTQ0R1iVpTpkMaVTdwUCc6VzCu5qjNR5fQhX5VJU1Sl
hKe4EXUWpwJGuqmLJuNXOIgI6qpq5Ehk66zeiiSezwEwGKK+/gDTneNs0XXWPAFgnsyy7ZOmWiVT
nO6maKZ2nFMp5lnTZHUoYhg1FmlxnckGRyoaKdIsmcd1TPCciqaaZSVADjAtpAhgqQtAhKSe83hb
rRqRbZL5Ks3SMMK5zgEsCUuQ1Xyd8czX1ZNmu8wAcsYAgS6hX5w08+1zUZQATB4nmfpwtRV1vCxS
gb1gJsCyLKSoYNmELhoMf7moTKoSvgNkTQVd7JjP1aDNtK5W11NYrsb2YxwnFXmRzQnd67gu4qt5
hiMwinVLwh1OJpsKVoaDV4Cr5zAYkgQQ2hpzCQhcZA3CW3XIhUvAbpG4bOpV0qj1xLCIaSyn0B0Q
oFZHwNFazUJXEhoHMJoaayGqElBXNAYFQ+JIGA9+AR/A0MDlS6YFrPNqVegxcWacZlnJAsGHUbdh
JF4RCyAg1apMAS04I3L8+aoJCdCyArojirP0uYducTOtZAa4nK+gEzVxoac11RXAvGokyBQshNc4
BCCXSiQ1IYYKvxadoSiQt5ZV3WTYhdiXZAPeAzIlvAZ0zLcABrAtLAcnVIydySTWiK6zdZHdQGNa
1kf1BEs/4+GMHCKnV7CAWosOLInwcQWPkgWGxaepquj4uFggcCI4PhpcbUEnDOBHUm+XTfVETuO/
/PAjvsjKpEqL8vrJNNvgc75o8D+Qk1jqXzxQVqtHQIE0D7CQsjRPJKL6N7IS/q7or5wXCT9LGIz+
b2pkE/UTYKCvAGgDvwfHIalCReqRpwtYNWp9qOgJq68sMwxZ+RGjIWZgpqYGIY+OgaR6VPESuXHM
s0/4v1uA4RJlK3o4GAn334BEjhQHMAs9kLDCnEMkco1c0sAv+LOsYbXw5SYE0j0mLQqSxOIHUvOc
4AFAFWGvsnl1MxjC1PGqmZ43m9bkA7f5CP42YCpIKFJigK24/PvZYySpHuOnKt1GH6H1WaNGao0R
e6NsT3EUZBI9wC/FNWC7qqN5Fac0RGsApAF10YpkEZdFDtQ7lXp13cFktaqTDIb7k4PV1z+DPp7a
cfYtLU6thjs01jIrU4PuwU1Vz0AxpWC+iOtANUgkL0ke6FBlYknXrMq8KAtSlMCAq3mDwo88SPY2
VdN8UJx6uVpIAzICdp2B6MSoKBrS9sCo2TxXvS5pib9ldQFaScE3IMUirokDX73+4Wk4sqChEqVh
AOCkLq7IMBWkHuJ6S4tfLIs5zMbYey5gtiwB4TCihD7DJktWChzlaAxFiZyLC0aVs/XwuDNi+pFd
Ak9QmeOVvtJmoyjJSoMiB5OAQ0kyPtAhtOJJo4GAjrVcKqkssxvjYgycyZXeHDn6H/T0tEqlbwcW
8VbZgrijQjx74ICiNfQedWFmvH0FfDcHmQpC0Obqt2iKRRZ9gj9DUQFnVdU8fC5eVdTqxeNkGpNT
Awi43T0XF3UNr7O6rurn4jcEmZAUl1t0kba7CBqQ+MRgaedzQjNyPD8DjMye9L6HGS2orBuCJSAY
BQ9gy3PE3Y/fA+xkRYcIBoMS7nxd8i3/2rrLk2AlqdJjJFdejEfr8LcvUWKBIjGtwHNCn1fWSXSM
PlBnqAA+qdXCEpGS+FPRcSjMi4dkHZgjhmr9AugMYiFGHgsgLW93x0c47wy/1XEJToO2LtAHO41n
E+AcoHB2fASNyRf6nZELXRzvHQF04DCcf/rwdGRlYgc+Ffg+x0dFTmM8eCnKYk6TgUZf1SU+DvkP
fKc5AbHkS/xL2Rt6+LfjQpCPQnZSSQLiU2qnB/Tov4+P0mwpNQIIQPPDxcMGwNtYXKBdRtCw83gz
EU536rUZEWag81FR7kEvjQsYS+2wySZCz5DHhp7jdDxSTkT0pkyzzU8wQwB+2ak4DScW/0d6OFBq
ybYLpp6qdqYCO0q6iL4j1mG6eqIe9cLGW2cSnob+7Aj/OCoK+nVGa8Bmz/WL58wn6utLkcdzmSko
HUQS9g2IW/8DYpbhwY9/tD5uDbAA/AMN8B/m7ZF9NRQWEIRyaJfEa2qvrLJC4UiTYYYuhqf4iv3P
6F12EwAjH1UzjRVLbGeF7DpGl+RqByjbwZYiJfrJ8kxq9R74QQxQ52Ab6vWz2LRWF3r8kHkLAYxG
F+TCp3ZY11KMM+CGl2Iw0FPACi1lnWmOwN+OXoO3WDZ5MB2KwUkiTjafy8EQOVRNBcorVKwL88BQ
NChgngUKPPfoAt347FN1SegPptgnABUQUkeRwcStXoOBoaFSG/CJpiTdgerYaNFPqHYDScrWJ3So
FCoOjubyir246KdVnmege66i/8bMgQJrgE1a2rvLO7D68FgjfvZn2aClkwl4VhaGA2aaAywDaMZW
YzjE+e4KqPO5OT1JQBmffB0SjWZDGhg0fEiYbC13x0tR+L2KUClJ4Hg2dZ/AJcVMj0bHG+Vujdoo
KkyCgoOL/ugHlPQfWV3Jv0bXlbgu1hnlQP7n4uP7y7/+/uHj+1e/nl98/P3XD6/OPl28fAaEppyO
a1cLcMQwUgkatAZ1RtE5++YYlSlHEpyVAiJ+NhD4DS0veDOhMrv7lhU04qEK7qJPhF8yd8oMVpI8
jNfgnwYDs45Br5kDosRNPA/gNaMdaaBY17Gqbdt/v7GIb0ANdjVXE72trvMARBQYIPX83KGOvE+i
Zz8iFCq+P1kzk8yzMkjYYoWGZWASrUV46pu4bDTwVuTgG7nIECReFyWMXaJyHgBtf7r4+c27FrMQ
Ww4+l/D54t2r1kcQ+WIovuAcLKZkKtntYDkOaJIQgNzXAKYPGZOFeCGeiv/8BwZ8AQ8uNgdtFy2u
Z+DlkTeaYyJnwCtOVkQtGH9cPEIk8fRiJL5MyGvBGIc5UPmLOsOB8SKzI/i2yYzTH9niKktTE+CI
+DpGno7AdyFyqpjqFY2hWAKRflkTudUKUeovldQPGPXOcnjkl6ACCNU9yhdckUkYGrJJRTd5B+Fo
0P2k42AX+ByoJ+8knzxIP2kJKA0FJZJQ7qchL/oOKioMIiElU1IaUkqkJRouGf2cQSSwDgb9WmkQ
ktF8xlZTeRYwJNu9B7yii68rAI6nHApFvdAYN8BwvMSAPvD/49XfgvOMFnDkAzmJoig0g/EDNpNf
RvTJGt82ENxJTU+y5dOGbOpdouU2UJT5lnW4UuOswi7h7hXQ7NLgT6lHVsdkydr6eMhewtPqx++/
hyi2pUzb6lT5OFpxtpTCk65YsVECHhloiLVp3h0fQr+aujsPmE8JHzIMk/vqKcrjjcTHrF6VnDLc
ZzajzyXOOPpcnkDMyrPvA67LoL0g8sotkAbZlGZJM+ORywKT69Zc38TSZpDuB/3AANsB4MHLvboM
NcSDdkIqaC/JZJc6Q598FWmVsd5YY3eqKXS0daA8DhHnOlW/WqawuBAw3R401HEtZfT11MqPkY7F
OJXGpq973EEfFWyYERdrZui7l4fNT5IJWYOhXsbJV7b5nWEBgFD73OABUkXJSTWoJBDOy/GmMLmv
4yMOdu0bASsflPGC6zTP/jLA6dEvPj7SgYnbtJ0TA2PUqAof58LcxJcdCpMYojUrZkE6uXidNagz
8PozYFNAOqyaO//1L6SzvDXjepwF00qE0Kstke2FiMF0v4Ofx0eNXGaJEA/xzScY4xIfqQhmq1Yj
p2S1krqahtTnwtV48pDaRb9BEOJ0Vp8LCIDqFGOWnKeH9jjdawoxhC6AibPLT2KJGKMnCGi8db2O
MZ9qF1ZdfWGy8dTvr75k8AHzXC4KDdoA51wihB443BssYSIS+2hILcnLWNMUanmIn3eAT1gIj9Wd
vK/sKDH52y57Sa4VprpkuQeZwpYHOaWMFTFbIJllW1wZjPS6H1Bwl4X75Y1eqodbRobFbYHM2enB
vKQ4yQ1inSSbyXlmm6aOWdo6aTdKs7XTUW7i0M8T6oSpShbmlCqjehimOdCOXmYNZjtyE6RwIS36
gP+Roc0hdPCMLTluqtnlrFgyCT9iRXtF+fJDWcCnNgcIfJITTISwc3gqrm/fqNLeSOgiX/S6qs9Z
19UMkKq1UFogROtR5hUO9J1GfV7d/ipRABE1JDQU83lshx7Lqyw/2AjgvyQWQsFwGvPLqr7YLGvN
JqYhDv6JdQB2wPbUzvLZWZlSMv12BwtYzq4NDRAr0TmGEMEA91/AMnHRRvjn2W2+Q+rm1bcguyFU
5zJiukYfKoj7YQBgiL+DlqKPmLWYWrG+FeRxBSZD7XIUgFAafciWd15B9FEQRfPofZ6DSg9KNdHQ
e3cBfiM5lph+AVFTNdvokv+HDzIBMhZN0OXX6CxVQTlg5vEznPLxvAqJNcfzajQtJirX/DRUWRcy
nL8Pkfkh8i3Yi09oNsr2IRYbTIhp+bh4/1q5j1d1Fs+M39hud3nxy5vz92/fv1OtcWyVyNqTTEvF
ify8efp0YKExJvjoagtcp5OXLhuyZKOJojwmKrb3N4Ao3daqPr8lohdUFHILRqNj+5W/oWZK+/Rf
nSVr/GXYIi+1YnsNj6FSZ8xwhM8csFFclzEwXwZE+ggDwH84IqEYMLekahM6PE0UqME+VMRt4Ljr
JGKNGFxGF/NsEThBAnJepzdCmLp9Fes3iDaYHb8Hvt9OxNmZZF7qZPBzJ4EvwWtNppwtTtMowPmY
yZNYZmz2ERHYY0QBEhMOpTJCrTLe0OwT/EZzfGfogkgfCf5Of4BdQYbgFbEMmhQbaiHxUs2jOMlL
N7hJI7ItgH03Q4DE/q+TdMBZHiI9R3FHzAZmdHrU46M6boqSc+ua2zdESD+iMpNqJgkALkMTYo9Q
PBKDaAB/ubEZkjh8DO3RRU09dP6clQabijpyaamzidDF0jUPRR8yaXLp0scdUjtmI1UY6aOD7NJB
7lSKvE1Tbjsxa9XywvjbS7meZcM/lj3Tnh6HSGLVRxqO54lgVjI75G3gi9BWUKAd5kyiMylBBqM3
EkxLoQOiNm113QQIyV4szKCnJFFGcrLgRr+W4IDOtxh4hWbZDIKaniB8yr8V2fK5E9Yof1VGbwvZ
GHhUYW0TIIfmc8IrJiKfqVFpKB6hNJ2OKFwCIHnIYKYbH80ePdI/00j5fQaz+o2KdnQr8qndRvgC
gTeNrJ4drx3CafTtWtxG5txhN1KwOIm2khbRJFmfXEty/v4duPEGPdx6Q1521cS0mQv8oXmRFFi2
XmZNwXV2jHVuphXEmNfgDy89+ipylA41GNFmHlSs9IrSXL8PLKp9htEj9otQ6UkP/tXN90uEEgkr
W+XEQXFvYQ9w8QvHGSUtosqtq0LRknIYUx00SEaP3nShdpninr0U7O5Vjbla3HyR0H5B8GZ4RwZt
Lzy6x+7J6BgkJmWM9tSJBxfoKQ1MOVmRo1hYeoDfF7HDK5WwSspaFgtwTiplOnvImDAdA5sla0qj
LZLobVXNVsugDLuayhpLSpgbHdOUd4q8iWbcAQiywoJVAJuvFkwj6SgfjaQxNOCvQaGNs1ej7qd7
IT/MrjGq075IJVzfiEtsNNlar6YygEO/0Bp/+Prdd+LBGjQkq5AQn9cY8IDnH1C2F2likE+pKeSv
N6WZXkX3hC/KPoqH3ThRUTPLSt+fw052GwGqiJt4PlMDmxYIMr3vmdKhuXYGUPfDTONm0ls+PNIf
Lapd/6bxzCfrM8e/GnWZZfMtTPLQyx0/pGxtoazHrj2jGYJn7eu7CdudlBPJXRBtwUb5j52ml1ix
vU/Ds7qOt/dp+Eu89Jr9I9uqVgc6nk/jct8Eivn5i8rnkoPwPu9lw1C05FxnEhvPX7ShoXWsjVd+
l1N+yCfvdclBsownDhJspKvjq9fFdQGBGDf1vXUClXX/mzLFarvd6c5mLy8wRb3ADWZVTUahkzIa
elvTtTPAe86phzliABp9YbePeBHYuBWDqSHv0VRPdI+muLeJkhCGyuw9YO4gFDZHYfYT3LaFOesR
ZtNt5CgHsfEbuOkMbkceSPSv1jhYIzrQ5rKJDw1DCre3TZrl8Wrug8oM29q95G+/QhOOS8aKoGsr
XPxpvVlwP43rAPUVvPOCHIy2jPOPuaRxkU6ArXUrYG5tl4LKmDpgnnE1sRqLn43X4xo2gpRTuXfB
KjMtYyYAcAjVMufSQGwzVmOZAdzSgVtG/ygw/0LOJ8dsCAa4r8auM3OPJYuks6D2l/6lMaNgbNGA
Y638alyhmzEyVtvj33IP/3Jkc9ksFGd0d0FtordT49kqNgh0kGSQrd/s2myNobwdXvcHpgz9lr9i
id9yLnny75fWkT9796oNhB7EBcO82x0Sw3103RwkK/taDl07ALUmxywrHnbJ3haNmbwxXhVBQFlN
mpxVfLOmV770ENDWOnCTO4NJ12NgvxKIO3epezFvbOCCE8wMYNlcyQYYX4rC2rKhPZhU95itsa3q
RVqg3Rzb+yvXWsDzLdu9jOyse6RmPXECICeqcn6pnXFqM4skj5oDaMehdiRUx8JFr5Q6X92Zd32B
bJsXQKNaJkRH1Xe73TRMvmGv8PWq3JeKcezPUSVcjOabSattVwY6XbDNxIKNxMrLrvdPySiXRMoW
j/PSuB0O3vq+djWctkp6/67dpVVBY2l5dqF2XGtyVD0kIusgeUME+zlcsAOvpCoztyiHp8Gc6iLW
FiHWLjN9gqu6KUf0Q+U/8CRXXs3nFZ4TiCn83dJLLEWGERXjcNeBTiFrP4Q9EoKCHB384bidqTAt
Q2GbmtK1JgKPPk4nnfRsrV08k0swkx2ZXphe5BF1lspVMPY1aZYPeARO+irIt0Httnfao5auKPer
iXt4CVWP70uuTUSVWMMQ/Axzhn3C2eI55jpdY2BT6OwlMDkw4xmsowu1twHVCKaVlnW1qNRZjdLu
fOAicgHsM7+JtxJLfY0+tUQHIhXw7SRb3U6ydcRFk72p3lDNuOv1DAU4jtfZnmCXP9mI94GKGKWJ
GQNu07+H9qhpmbBsQj96YumegfeMSYkX4hEOzgLkD3jjcWIdUUHcQRU+w2JLL9ajnch0ZMspZn9a
LeeZ+rguwDT38y22oK8v/69+llfU2FcB8ISLGwwZPIf2rUacLXEa0dh4KLA1tsaBxRe/GHaLK76e
b9WfqJMOxVvA4LQeMM6s6td4hKlp9RA+fuZaG8XRZve8jz7jPB1AwIGFakdLJ/+Vu6TX2FnigRXe
c4H7l+ZY8K7a29xL67kuVdV1oygVZzNzWlVSCRZVVkzbqshBxbppVoNnO8u2nOXVL+osqWo6fOzr
zwPqFjV+N54zyb+gUunRofiujjKZhHe4Tl3/ZY8Db/17r6pni87WuzkctN2lk1W45qHcLFytULfp
XWcborzkwpQ/LIkhs9F9asKsPzvKtjba9j6FX2AaPNHWqvk+GkSDR3lpksweL7UYg/ckueoZXwzt
Dp/bujmU8BwKM9lO6UDniMt+9svL3kDsI0mhDUcBD66wir+Jp7hwLcktQY7ewjNxCn7YaEURemn7
Vuys2hhEKSsdZMO9s5w1mMZnat4lDu3QXS2G4nUXyukBCKe90Lm6EkccF5NJ5JRHe0Fqleq4HNeN
YvuSDL/xod1DkFCe/yAcl8ALHmKSaV+wTbniyR1BNH73PFMNloIXD9G5+eU2HD8VB7IaF/98i56R
//LdxT/3Y2o80W7d7Sb61xC6/nvn+s173DFwn1pEoNZYN5PqRhDKN9+dSzBtvfD/sKumZJX2BTqy
is/GX2vF6/cIpX+Jl7g0m1Hx4PAI/Y9sq7imB7hDgB3M5jSdLI5xgbvFgh6lfygts6YrVTgjMzRu
PZ36O/5TWRs1IOVrFCNz5sZT4cqvXfVxhpuN8CtBxCAjy5A4UQ/nOTmjuxNGmIL4Ewmju8x2vnaS
RVqk1/jeV7u9DOnZn2/g/3uw/87Fj3ghVnuyVA7IK5OJaoPekqA91brWYK4u21e3u28XU8G7q8M+
DtE94Bv2cap/35Jea9YdlQ++1MSmYMFBYrQ5nhGbzbP6mq3os45N4o/jp5OhTsF6tqgj3xhkUgos
+//K9KnRvjndty/nnW++uZZhYZCmwOjlWdvOdz/QNuHo0tOLaLhfb1gTuHEN2FETaqzD0PHfO55o
rlxRN6fC5+Su28n1boDoahq+JwG6RZz/0mhQKj12NToyjdXAwBNLNyOj93QwP1icATJx+N+w6JoW
Ce+sKMTfIACU7JA+fqbF7GhJBWWJLqT+Kh6LZ15soN2Qi/m8WOIVZ9bvqD5UTilAjWajA1IboS1X
e2qGIEWlpSfuA6poQbJrSVY8hPnC3j0r7ezwnnKYicxtdgz3miyWADQdgDH1YhOGtIvF2Nhk0RIb
roTuPt9OXtadYpzsz85Sxn/V+HuGtZ/XOJuReB/jrUmxmZ1Ex/sCPBPfdXac6uEb14+0vHcLsaAK
ALMbtUsBRtvZPKeaTK9RBk2Dh5oLL6Ss6LaT3+3RA94vRfL5vlY7lLAj3zdBm/MT2scaOlkOx5e9
V+mBs9Z8VBa3vrlFhuci7Rpib+8LbX05UMFpK3SdWWyRHAaF0ZxNUfiw4z3fexP9PdtLcuMZMVMr
50hnENWub7U3NU85j3jndhT9wvWMKd8HvQ8n/Jzkgj4F3Hh72Euhr4gwOVEMuTB7MPEgcmS34C2n
7XtcgOCn0akjv4WOyWm48aiYPBpEDwcTXdVRt1PayyxRs+MO+hebv0W311kzXAKF0Yugiyl3wens
dCiwLiToikW+eJMvTuJ9Iv7NN+3tKXs3SHwr1ShD61LNEdpda4ubd/WOp/bUQHeWXZJ2wUX7SFqT
KKD46gLj9zz1UvOmQsIb34xtZo+lu4HCGfqOYTjk6eysmJhNGnNvK95ceyUPuqV4aGD2zWPLngwa
9Rs4F5cO7oJN7YRHwHgrL5d34mbKlZ1NIRs8yYcVn6sM7wUssD1ewLXC83TqdrlGlFlB17apKzBL
3IGtLnnkW9aMBzsAfsWbAYBl8T/gWvyPGHcw2reJx4MakHY1t8RRfqoi0E+xLDCLbtynK0aos1v6
72cftQ2ZsjZXCl1d4QhR4NdV1WTnU3CyoDsFj+NnlPLWj5jEAjH+fHpqkpEPaKckHX1PpjZt2Hrr
7lglSfS+aefN/3DfMvLVVqssZzvxPUWb+475yIXaTQ0d6EjhIWUxG4rSKV07xxBve7cgl8oBUwaN
Ji61PKS+S906kYZnVWhrNJ46x8u8TtwLHGCW0GUT2iN/+vDUuU1q5tyiUzsXYfFKx7OZQwbzqkUA
NzpmUs06xLOd7M4zvSdc25Qa71bZuF6SqorrM9S33j1itspu1CSdDO6e47JqFKNx/7s2w7YRVRgP
Ncpk8m7fhWbo7uGh154TrzYwlO4hYK7W48u+jY3ewF9bXiTYyI9Zvg+U5co5juh4IXSDNOgx52It
4jUbDT7Aa9cm9Iubsj0mXctSYTxPgsARFSPR3QpvzwzK3yx5o4Lp+9Vy0NcW6yCZ/d1+a+EEimY5
yA24d6i33Kw/2impDOedU9FHxRyDpFFQeShojY1YD8AzpspfeGxjw9zZWFB1Nhbk5NKt+wrDFR+p
GRcTVfu8c8vFvfdc8EG4vl0XV24B8mrPvgteqD6QNXEX3ONYd/ZdHO369juCiDJezObssu0yWxJj
63FT7qGx+WqJ7McN8K0TLhzcAmLYL1j3wN+9YrBWHQlZtYskpLkhU93rQjrkwpGdQ3zf5NHrTAXn
FHAjt5v+UlXLpa1X2molFwwYxOXdR9l6syUaIc6VW3prWHcFtrjI2EpaLLXbd7SlB+1gSTy0IweE
TmtzASD6MV+5DqgOZeIgX8f8XhfzUR995Tq/fZlzaZa3dQXKKCpQKuc0bMMlSxs23y/KxZ16Tmjr
xaeu6LUkb0/9XcG18DbV4UY6H+eLgzjvERFY4T1kpC/lAT3JKt+ac58q+e1VYvb0JFPt3H6Jz446
YFve0gC9k7TPYJgTXPuOR/cc2Sr3HNmisQnrpXNm67lYYEWHrzukBJ852rXolNp9ei86mvY+NTS6
h8P6chJlq8FtCeoGqaOjVspU5UsRzfjLNOvlb+W+6BImPfEmze6tqXtUgvQVsFP/RMgtlZVPRRcP
JngbVSsrRb6Zc0RMXXaEbfiWC9rQkHTdlZ4tDR7zOZKDaaAgcRNhxGmc9gkWDun6ZGrXgw8XnT3Y
cM/W2y2wt44uSL05dq7X1dFw+5KF7gFEOt7u3opbmPm8A627fUyhtGIRtpXfxhrgCuzvxj0HUuL9
pf0HQniZhdXk+ynWWriT2fDuoCAPOTFbZ1WYcXvAjCeRvr1cCYp+M0Qbro6w0+5M2lqcOpfa4GFt
fQ0S7mQytyfZPPEUA4NpqkBIXYLwCH1X7O7b29u5M4NAMrdmpAbce20D1veb4EjdtmGr+jUHP0bY
S5bcqvcdvhWAEWjXHNxtd68tKcnUOMIIG82h2YMeXjotTKHBgVp/65FEN4z1+mAXG0dPHcpPgebT
9JbxODTkdG/o3WluwGu3uJxC3ci1pTsFi9I9d6u9ZNp9E5XiBf76gr8AHfolMLR+S4aDrwWmj5Lu
dHvhvPyiXqrESC8DKXZ3bnSeWnbnqzxcdqc3Q/+mjBMpTjYD3JxS4h+Y8scJl2+nkXv3TQAN/Pcb
C58CpfR0/zsDib79zIVFvVO5DotpzjM7LcLu4Cp41sOfu1UCfr5j2HO6px374WVoL3upb5Pay0Tf
D++ljx62FI/KH9WyLy2DWp9SKypzojImlJVRdxTryhOe1ETthzUsc+Xz/wJQSwMEFAAAAAgAr3uZ
XYC8JvWKBgAAmQ8AACQAAAB6ZXJvczNfYmFja2xvZ19tYXJrMjUxX3N0b2NrX3Rlc3QuZ2+VV2tv
28YS/Sz9irGAOKTNSztOWhRKfYHUSeHi9gE0bb4IQrAmV+bW5JJYLm2rrv/7PTNLSqLsvr5E5u7O
68yZs5tGZTfqWlOljJ1OTdXUzlM0ncwyt258fdIW6uyLL2dY0Darc2OvT66MVW49Wir0/ej7t7a2
suBc7Vr+a1V5/qnxEU+nq85mFLV09NHXTsekrCrXv+sflDUr3fqzL15hI7uJus7k1HoHnwkhFVq8
Plterb1OqKCjBrlfKpuXuo3pyGmVFYMHephOKpqf0+Fo+eFxOsmVVwndamdWRucJOSTJJ9u0rFU+
nPwGQdpPkoBERsB4OjGrcPzgnKwpOcjkxlicyLVXWICbmbG3qjT5LHhOPzAEEWzZuG7T79ofa//h
3rQ+4v1YnIy9wEll2hZFw8msGkpamVLT7JhTOp6lDDHltW7J1p40OwTAk0fSZasJsQL2iCdxEv6+
KDp7c1E71zX+TwJnYXcU2Gms5mRa6nfnSGOvOAA7qVJk3SGjc1JNo20eDSsJfWK819/x18P/EHNO
IfJ7iTzvM3hkV077zlmqpuy0kq7oHD6967S0YOidVFClzItzYcfJCWWq/Vmr/JIK1RY44gsNOJgy
7XQAZ88M/E4/dhV+IuZGLHGvVM7dZKJGPTqBh8CN/l2hO4zYr5Yep9PJrXIYP0sD3p9eTScrBdw5
vkLCUrRpv5G5GwgacpVaUPb7b998NediKUwnuQ5TQfUKoTCTemzL1FQ8qGIhySkPsFx911Ju0G9f
rlM4fXX6Zg5+kdf3PgQC7qVQoYKFMzD9XedvxU999RsMYX/NpMERWbTlGv9o+WgzlHmjddOm8MZ1
w4YWMtH9QlnDdrG8dqopftYrrF5ViSQmDGZM9H2DoR/hkASgNj+H8JvwRGMqfkT5IjN5VMRJ6Kij
I95CgIQ+9wkE/zI1/Ww4veJ4Qy4PbVfNyaX4ScjOyVj/5ZvIpTZm8oNRFpFGnJAFBnvFvJ6EodwV
j8lE6t2Y8Nf2PJMwgnCmHxswz6+iWcYDTJw6sW96cT+nF7csNSErFhQx5Ywee9EptRXHMf2XTkPY
ba68EWodhk5sn0l1a4OlaZ/dViR63m0UqVGu1SA/HdOOUsTPx2Ia7MZiJhS0OKOjzYCCZwNPQIn0
JyHbx8t32OQxltmMcA+l7wTKD3wV6ahYzE+XCfuPB5Wy3FPGhEkV08lm7jAjIpBBHboKnatSuOKS
K3Wjo4Enr8+OLJjUrwkNQIi4ZzAsAjXwvaodGY7nlMUla3te1XeyhvgLc7Qffr7kM1ndrKOQBs68
PpsvZQoWc1yAAiKHOT7vSRjAT7833pf6g82Nsumv2Hp9xlUu2DxAHwpamCVqwl+DcCvLoyNM5HEL
Sru9ShqHqhvhZsCFnQDVG7k3MdQXytbWZKqUCtqgTW/5QK9PmwO0Q+HorlCe+CJLfwBbCuzeOQOl
jue9bIlqBItwCbXBHUqrB8ZBC0jjSlj7ghVNubqzovsV3Rlf0OhRwrrTNqXJtMj7qK2nidACxcbH
Z8fyJ09NvGOyGdTxT7+dMFBpmoIbLxcv8c/yZRxw48XAdEniV1uFereWh+hBTOdhBg4PJRMspQFQ
2cHs8g2nqAUUKDGoQTujSldX2tFd3UGaIR6mLMn40O5dHm96vNvE0Ovdq5HpIJQfrqOHx8CTR7mI
DsTJQyin6zW5Gyrak2Up6204tjvgGAxcIPJe6t+Kk7+55DY2MNm8QAN995SIJac/e4yP5xSp+2tJ
kneHr70qGTqIB3QmIJL+wqvfa3vti0QWdoVI8OHFIf9vJQ08CVqD19rBFtTxxh9/iNXF+4snBlme
PXv2Es+bd+V1jXkpKj4461/qAtYYEMxSqRxQQF8723YNP/LB5gDSCcKe8GuJ31UcYhY/p4BoXdIr
/+iBxpKHo4PkAYBdfmzENvgBFez2FmKz8z7Cwv7n1bJHf0tFeZqwi56lf63LpyLNe5PzRKj7Md89
0iv154SyrVhvD4RsMaRFz/YgTpf6PrQ9ytLwx3DLF0+u+XFDBkVbaQd10vxWRbiS+4G2hEYGoo48
93BsXoVyTVhvrGATRgHRszTwk74egP4H4RVZfa28udWMDqxn/zgktxE30RD2qe7sPonCer6YL4NQ
bjaCGmE73j4LDkL0h2dd7hDy6fjCmNM6eDK0m/EYvav2oAkItOICF80LtP5OWU8iCZ/DLlZnkm+y
HyL+V/MDfbnZ/Odms/M4/T9QSwMEFAAAAAgAr3uZXfXaSSsxCQAArhkAAB4AAAB6ZXJvczNfYmFj
a2xvZ19tYXJrMjUxX3Rlc3QuZ2+9GGlPG0n2s/0rKpaIuolpjPEwGRKvBCFDMgnDCJNdaS1klbur
7Yr7SlUZx2H83/e9OrrbBwkzq10pwXW89+rdRxc0nNEJIynlWbPJ0yIXinjNRmu8VEy2YBGnCn9S
Wuhtrv8WVE0PY54wXOCBYHHCQg0p5pniKcOlVIJnE40hl1mIv0BVwZleaii/2VTLAjkQs+5PRzd5
rgjgzUNFHpoNHhFiqDQbckrJ8Lh7h6w1V81mPM9ChzZgSnpCEMFoOKVjnnC1vGFyniifeMD70CHe
8Uyd9Npk7Wyc54mPzyXktE+ECBJ+z4Ck5zcbIR5tU3hYNRvp1hUSwps4F4S3yUyToxkoOAnC6Tyb
yWDGlhKfaoTD2R3pVxcJy+SQ3zUbFn+0gZ/SjMegvRqJ1JAAbTGNxmMyQZQkmLyC1bM+yXiiIbcZ
mmwxpNHdaZgpYIb8g3TMnWN3ssVuA1/W/3c9AlxvPaHPth5YE6YkCv8EU3ORkRCMBmavW/0KfjxF
9q1TBbdtIsn+QOWCtcEV5pIRY1pv2y/a5Ap8Xt0wdHltfBW8Y0nBBFpdBhgR6moefMzDGZ5ELGaC
VOefssTesKJNGMpsL8/ZhGd4AcKyuhFU8CtVNPGYr+Vao/g2izxWILUsapORIfc5B8Fpgndwg2pr
k4IKJcsHLQRGjQT84PN1HMMl0sDdgH35MR95oZAYsENBL1or14XieSbxVbgNjCr7RqXNxj3FQCvq
CgQriZoWxOwjRJCHmnluFAZHD6w4JXiEgpySmjinTqrPIOopsr9qE3i4jSwDCaE1Uxfjzz/JM4jT
6w+evyZSK6MKXtYO0gKG2hjN76WcM+nXnQm5BarOn27Bgc4hFSb55Mq41h+QFaM139IPCUxPIGQu
g0umWHbvtf799uZ6cDw6P3vz4eP15QhwRzfX17ctvwzj+yoghndVbmtg8iyzW0Pyb4yAqoBNvHxo
wTG8/bJ3GOaimMtD8OHkIEwicRCK6CDMs5AqkPG4S16/Jt3Oqq2x2Ff289FhfNLpdiLa6R3/EvUo
64TxuHP08zg6ORn/0jum8Zi+fBmyODr8xkQuj4HMUfdlRWdllXozzzyX5oNzKpl3H+DabxPU27Z+
QAwRWkcAHd0wGv0K+BWR33KIDdQiqMWQ8m1eWHPRdSc12aAxzqOlSbkz5g11xkUqqDgNhOrO4xhB
Oq/06jWBNOUhnv/K0sXjF30S5sVSXwzh4PQOEocIq5ciLpCKCm5ZWlxwnRJANCvYdcEynWQ8gHs6
+xoI4+MNWFKx83k4gxLTGreAtx9j52V40QLej67Hn6HgemZzw76Ah6uHsaZ5SoAo5GG2hBW4NKxR
R6dEVy6vVIkPUabrfPA7W6CpIPeZiyfLhKlAZ3ft2MaRTR2wVuBgg24Pfl+8sFR0eYCuIhgUgKBi
r4W2ONzrdCNglGva+DgEzqjtNAYQVuBq6YQeiPC8LjfsP9REv4DQrl/DXl/PYMkF0IF8AdmIKRqB
dOURvrPatsyGEowWGloFfWKM4eEO1G8AkKi2mwiHfP+o0+2RU+LxF0e+3twZp3SC/h3bogOTXIfB
tqHx+Z2GNhdO2U+SUsdfKSXu2gTJBEFQecQuVWhGTQgFErLYgE1Slinp+etxkeSQYZ4UDdIo7G9G
oqu89kE8wpQka8ml1o62Saet8wgK41voBXCQ5RHTOHDfcY6/3rZVnQ8UdmU9WkfxFMwwYOIeqoyx
6F+zBeq9pJXkNLqy7eE52tmDx8qG8dOn9xfYE1Qng3dn3Z9Oth/EqsqlLn2OnPGTTVZaNFRzmhBb
bQvEIKhCFATeqnOa2qwFbcryG3N0sWdX2EA9hVPdBxia2U5qf5UKCP0sDfKZ6SPM7BJcMFa8/QJi
eSmAbsvMvoLUUDjSIoHSr1sMknKZUhVOjdzoJGkAfi99s8nMpq4OdB0sQDVYI5h2pvJCb32Lga5Z
hpTetuvz0sNTpF9V7q+gqZ1A3o1pypNlf09CvuCK02Skk0R/LyLGviP9Fu6Ra/xFtkZ5GM6FYFmo
YUH0R1qEe5uTUCJNCc5qkePXQgZmOwEuVOuT9CgV00QCAZwJVtYeiIDNpykvuHpNenpRVpiSqIJC
m24RBdC9Lun3yZHuAc264+iDvs0AG1y+ManBljkItzFxd1csHSiq5AYK5lZ35T2nDp3qnlFD/J4v
1qhOyX4Bjec7mkUJc+TAPa1CHE+NKTjA8xrkw8reuF8rs6jENX5TUsDXUrKvJyEXN+4OHzTKKsEh
bncFmgg4zBYiAP7aZOokgYaRgaV+hF0G/WNUavyY+KwIujBMA+7a+Q0kZ4QPEMdnOMF7qb+hJKA7
3ciuoNogrOpADXhBk6S024CDu3tU+d+1+Nhdb4cYeBoGkFFzf09ZC+PKBRc+iKDwk4ffjSyBY5Qh
5WLHhRYSAU8NbnPQ1hlSOqC1jWVwVWUk/efwkLyBgUKHtXJp3VpPSJIvMqKmDLpidEEyNT54KEOa
QeeU5oHrBRcTgl96gn9Rri5FPi9cjC9swC5MuC7KYF1MgrMo8o4MY5PcDBZl9jWlGoAu8qw00RSJ
7YoGA71h0EciYwgsAR+9u9IT6Pcr1W6nHe8uSLuB0a/p43UHU4xfOaYK3gqRC90hl7bRZSfiMQgK
c/OebOErPCrDwQy4665sre1VJQAUiiayvY8Zhk33U/uwAq5lcq/rrJ7ZD3rBOyr/APb5Vw/wgktB
iymiQKcn2HjOk6jll92XDQQupCIThDQiGM7r2BV3+Kmnxo39uGfqxRzd2/Y99a86A/BFz9YLV+c3
extErr4Z1DorHGfh6n2VWTQfMTASb3GCoKVG8LtoYKyHwKGvH6qdpkhi88GWLbgE05TRSmvHoHjB
sNOw04Dr++Wwc/ekHllRrvOXmZS9FspwELEE5hG8ajkZRv/18LE5V26PIfjgzjHEXLx66vS/MX0g
tps+nBd/14md+/w/vEd78W4nNn71v3CrUDAcrR5zre26pCFwodvbEWKNzCdeLEm1w/L7848qUz0f
oO1D2wynpg++j5dlAP+TCR4vvXqOWVM5wD6icbzZVDi2fOmjA1Y1hD5pRpzg4FflGUvqBuuHh6/A
zLfp9jtFMA5vjKZpathNw9mKu5jmCdMQLTdF6e/g+tvlqvkfUEsDBBQAAAAIAK97mV1+mQlSvgYA
ABsRAAAeAAAAemVyb3MzX2JhY2tsb2dfc2VhbDE5OV90ZXN0LmdvpVdbU9s4FH4mv0L1TDoyGAdS
6La0eQBKS1u26RBmH5ZhMo4tExXbciU5NND89z1Hkp1rp+zuQyaypHP/zkVlFN9Ft4zkES9aLZ6X
QmpCW1veaKqZ8mARy2mpRUeNo+7hS9xIc41/wpyWkR53Up4xXOCG0pIXt+YMGGhYmyXPmdfyW61O
h5wKpUk8jmQUayb5Q6S5KIgosukRiTOhWBIQcV+whGQijjLyTVSygH/FbnNWaBUQ9gNIkZWCo5iR
qEhIYoRZXoPz411QlkgWj1l8pwgvyEjoMcmigqmQfBFkDDQiTQkw4hNDFbbSqojJFfA5Aadk4nbA
omz/9etTUU5RZ6rJtjMpvPLJY2srFZIMA5LKKGeKHPWIjArw5fUNL/Rjd+/gVUBe7b/uzvDulg4v
q4KC88JBCS7S1JL5QA9y15lvbZWRBHuRr1DhB6ZZMaHe32eX/cGL4cnx6eeL/ofh4Oz4AnQcXvb7
V56PVAmX4CFH9ecdfF6xvKSWWUC8B7WrrGG7loCncP1ZjxQ8s3JB1feRjjLKzPnMcGUpk8jxkuVi
wo6zjAJnc65kjNJqEISfBC+o0cKDIytDOZX6JSsGWkhG4ejp0s2lHlHhqWSRZidVfMc09Uae/+YJ
1CORTFG4gTQYUAIPen2Dn9QD348xagmiRciExKLQ6HYPIvPKMMEwc2Sw9wb+37p4w3pnxwm9Mw5o
QptSLwElOu29g8QLCG8f7ncNJzRkGFhbbAy+VpqCc8CUgNwFBFWFr6gsMx4bWHYEZInehbRiUQ6X
8qi8tjl2Y/8evVhUoLL0jhZUoNyfrTtnxTvWPagU39knvZ6zrNMlP38ub9X0kpUukirEkqHh98nm
J2YL3bd8l6IKvIAs/MLuBy6Dke9ezbLWCZyGPiHtCWnvTMBSFiCdYzir9b8Qt3DTatVrJ8aPPUsA
Gi+QzDagB6sLfRJmlI3Sf8TrKmIg/otwAQjkjRvHLEoGTE5YQg0Kfg0jv8HQk8I6akTIRsQlQp2C
8D3gV+iXBzRjBUXU+Ru4Q+Se2aQ5+14Be4vOkb8qloOkVaeXUoi00eAvKPTplGpZsTUvohRzO+x/
pv6qUwNizz4qVUG1/F9BxRIFgR0GNglBM9cGLjiUd4gweD/KFHt6oCeRbPoS1H3H7j3IqU9d9wIz
oKmcoDOt4/Gc/SgZZHeCmizk9fWLrilOjw2WsMnM+4sxw+kEWqYhskZVPa+OzFzYDqRwqPgDW054
16bD80h9lSzlP2gKMAE1Padwx9txq3NwjpDTd1zueB0wFtoGef58kcOgShc5hA/fxl4DktG8G10C
DtE3dLlXWMcjsb+hfKyUiRrjdUWofXhtGNwgJMykEg6qHP7oyF1votQjUF1ZkdD5PJG6O/WkscFn
NeYwXWpCHzK7u4INr2AQz7zKNC8zBtXIDC5RxpIGJ5DKS1zmaFqvbk6jobs8NNmIBxjg+ZdBBCy8
ehgJNuBuk1gEF1RMV6pw9ZYcmEVTrBz+SskWJ5yRENkjXGt3TTE3dRfWELO9WR0ypXGy3DwaLFU5
c3G3ney2tWc4GXE1GNYToIlljQ1XDOqBB6eTRibgdhVvKK5BHNTCPw4PN/TKdcjVmKubEWijcCxC
E3GG8wk9txUAhgwYpAOCc2/4rpKmlTcpYQqDJEt33QnoJs3IZyi/iHtay07NhOmwu1RqKCgNZtRe
CcPQX/aLu3sWxWOaKjdwpmR7gQeU9SoldijyCZMSnN74wbCZV8srZ7dN3NqbhkNAnsuNroTJQQMg
Cas3ZgvMIdmqHElWk3mNHGFzhsohauzwP47UmORc5ZGOx56/xt9ROt2/Sphe6brOdYD/FQ5q3tIF
esCL2DCXerlIgY2YPzVDwLep+TWAmhivFwBIBpPuOJyW015bwXxacpbg5gSbql0vJL5JH3hCleGp
uelyv7Q9uN5Y1k/+QiHQWy7ToW/qMgmNmz5Du6AbyEVpC5d8c6u5dMkqtenS+iwoTVY0gXUzofzd
ODj3V68Nr0zJNczR2fA+yrJl50mjiZkgDY6GOCT9xqvA1bhWLrt2ySz8HBiO2O2arU3On1et+aPK
IHMTCDe3v6Y3zWB71pq17CN28XFBts0AC1CHF4br2vah4dI9ILGelqw5ypmO1p8ZUNu2xegbpOdZ
oSWMgaZGmMjZt6EKR+yWF/2S+ggfw8pNf7CGp+3APGGoHSjhNYD+AaiZ4RMSCEZDnEnxZr/Ecqke
sQUfrc2paOrqgOASET4DLDHgEbejwljkOdcfDWOYsUfmnWW0M2ZbeyG2lT4VRcJR8iOImLX+AVBL
AQIUAxQAAAAIAK97mV0waNrxMAUAAI8JAAAJAAAAAAAAAAAAAACAAQAAAABSRUFETUUubWRQSwEC
FAMUAAAACACve5ldEs1KfgQAAAACAAAACgAAAAAAAAAAAAAAgAFXBQAAYnVpbGQuZXhpdFBLAQIU
AxQAAAAIAK97mV0AAAAAAgAAAAAAAAAJAAAAAAAAAAAAAACAAYMFAABidWlsZC50eHRQSwECFAMU
AAAACACve5ldXW+HaaMAAADfAAAADwAAAAAAAAAAAAAAgAGsBQAAZml4dHVyZXMuc2hhMjU2UEsB
AhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAABQAAAAAAAAAAAAAAIABfAYAAGlkZW50aXR5LXVwZGF0
ZS5leGl0UEsBAhQDFAAAAAgAr3uZXe2u9+YtAwAAYCAAABMAAAAAAAAAAAAAAIABsgYAAGlkZW50
aXR5LXVwZGF0ZS50eHRQSwECFAMUAAAACACve5ldEs1KfgQAAAACAAAAGwAAAAAAAAAAAAAAgAEQ
CgAAbmFycm93LWlkZW50aXR5LXVwZGF0ZS5leGl0UEsBAhQDFAAAAAgAr3uZXaCVcHMnAwAAYCAA
ABoAAAAAAAAAAAAAAIABTQoAAG5hcnJvdy1pZGVudGl0eS11cGRhdGUudHh0UEsBAhQDFAAAAAgA
r3uZXYY/1+1aDQAAICkAAAwAAAAAAAAAAAAAAIABrA0AAG5hdGl2ZS5wYXRjaFBLAQIUAxQAAAAI
AK97mV0SzUp+BAAAAAIAAAAKAAAAAAAAAAAAAACAATAbAABwYW5lbC5leGl0UEsBAhQDFAAAAAgA
r3uZXcOxHi6MBQAApDMAAAkAAAAAAAAAAAAAAIABXBsAAHBhbmVsLnR4dFBLAQIUAxQAAAAIAK97
mV0SzUp+BAAAAAIAAAAPAAAAAAAAAAAAAACAAQ8hAAByYWNlLWJ1aWxkLmV4aXRQSwECFAMUAAAA
CACve5ldAAAAAAIAAAAAAAAADgAAAAAAAAAAAAAAgAFAIQAAcmFjZS1idWlsZC50eHRQSwECFAMU
AAAACACve5ldEs1KfgQAAAACAAAADwAAAAAAAAAAAAAAgAFuIQAAcmFjZS1wYW5lbC5leGl0UEsB
AhQDFAAAAAgAr3uZXRYQ8sy/AgAArBMAAA4AAAAAAAAAAAAAAIABnyEAAHJhY2UtcGFuZWwudHh0
UEsBAhQDFAAAAAgAr3uZXUg3AHpBAAAAQQAAAAoAAAAAAAAAAAAAAIABiiQAAHJlcGxheS50eHRQ
SwECFAMUAAAACACve5ldzh5stwIgAACLagAAHwAAAAAAAAAAAAAAgAHzJAAAemVyb3MzX2JhY2ts
b2dfaWRlbnRpdHlfdGVzdC5nb1BLAQIUAxQAAAAIAK97mV2AvCb1igYAAJkPAAAkAAAAAAAAAAAA
AACAATJFAAB6ZXJvczNfYmFja2xvZ19tYXJrMjUxX3N0b2NrX3Rlc3QuZ29QSwECFAMUAAAACACv
e5ld9dpJKzEJAACuGQAAHgAAAAAAAAAAAAAAgAH+SwAAemVyb3MzX2JhY2tsb2dfbWFyazI1MV90
ZXN0LmdvUEsBAhQDFAAAAAgAr3uZXX6ZCVK+BgAAGxEAAB4AAAAAAAAAAAAAAIABa1UAAHplcm9z
M19iYWNrbG9nX3NlYWwxOTlfdGVzdC5nb1BLBQYAAAAAFAAUAAEFAABlXAAAAAA=
```
