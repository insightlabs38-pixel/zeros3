#!/usr/bin/env python3
"""Regenerate the 'Source map' (zeros3.go) or 'Test map' (zeros3_test.go) line numbers from the section headers.
usage: srcmap.py zeros3.go | zeros3_test.go
check: from testing-harnesses: go run ./harness/toc_check -file ../zeros3.go ; go run ./harness/toc_check -file ../zeros3_test.go"""
import re, sys
p = sys.argv[1]
L = open(p).read().split("\n")
hdr = {}
for i in range(1, len(L)):
    if re.match(r"^// =+$", L[i-1]) and re.match(r"^// \S", L[i]) and not re.match(r"^// =+$", L[i]):
        hdr.setdefault(L[i], i + 1)
def find(prefix):
    for t, n in hdr.items():
        if t.startswith(prefix):
            return n
    raise SystemExit("no section header starts with %r" % prefix)
# (map description, header prefix); line 1 is the package overview
ents = [
 ("Package overview, imports, constants, and shared utilities", None),
 ("Content-defined chunking (CDC)", "// 3. Content-defined chunking"),
 ("Content-addressed chunk storage (CAS)", "// 4. Content-addressed chunk storage"),
 ("Packed CAS (immutable packs, DEFLATE and restartable records, locator index, coalesced reads)", "// 4b. Packed CAS"),
 ("LZRC: native LZ77 with adaptive binary range coding for cold records (DF23)", "// 4b2. LZRC"),
 ("Static-column codec: LZ77 with per-stream Huffman codes for records and delta programs (DF135)", "// 4b3. Static-column codec"),
 ("Constructed pack references: repeats of a pack's records as pages, relative records (DF132)", "// 4b4. Constructed pack references"),
 ("Numeric records: arrays of integers and floats coded by value (DF139)", "// 4b5. Numeric records"),
 ("Table records: rows of mixed fields, delimited text and logs by column (F54, DF173)", "// 4b6. Table records"),
 ("Code records: machine code by the fields of its instructions (DF193)", "// 4b7. Code records"),
 ("Small-object segments (inline manifests, store level 11)", "// 4d. Small-object segments"),
 ("Unified publication units: one-barrier commit groups, journal redo (DF56)", "// 4e. Unified publication units"),
 ("Manifests (immutable, JSON)", "// 5. Manifests"),
 ("Paged chunk lists: content-defined trees of list nodes, digest resume (DF145)", "// 5a. "),
 ("Visibility journal (append-only, checksummed)", "// 6. Visibility journal"),
 ("Store: format, namespace, and object CRUD", "// 7. Store: format metadata"),
 ("Compact namespace generations: paged tables, sorted overlays, consolidation (B3)", "// 7a. Compact namespace"),
 ("Sealed journal history: compressed segments behind the durable log (DF40)", "// 7e. Sealed journal history"),
 ("Folded journal history: runs of what a range still means (DF144)", "// 7e2. Folded journal history"),
 ("Version history/restore, history pruning, ListObjectsV2", "// 7c. Internal object version history"),
 ("SigV4 authentication (header and presigned-URL)", "// 8. AWS SigV4"),
 ("Request payload checksums and S3-shaped XML error/response types", "// 9. Request payload checksums"),
 ("HTTP routing and S3 operation handlers", "// 10. Raw HTTP routing"),
 ("Conditional operations (PUT/GET/HEAD preconditions)", "// 10a. S3 conditional-write"),
 ("Append to an object: write offset, retry identity, native path, lanes (DF143, DF147)", "// 10a-bis. Append to an object"),
 ("Durable operation receipts (DF146)", "// 10a-ter. Durable operation receipts"),
 ("CopyObject", "// 11. CopyObject"),
 ("Multipart upload", "// 11b. Multipart upload"),
 ("Stats and reachability scanning", "// 12. Stats and reachability"),
 ("Verify", "// 13. Verify"),
 ("Store locking and safe offline GC", "// 13b. Store locking"),
 ("Offline compaction (`zeros3 compact`)", "// 13c. Offline compaction"),
 ("Pack reclamation and repacking (`zeros3 repack`)", "// 13d. Pack reclamation"),
 ("Reconstruction-ordered pack layout: co-access probes, anchors, estimator (B5)", "// 13d1. Reconstruction-ordered"),
 ("Online maintenance: epochs, pins, live GC and repack (B4)", "// 13d2. Online maintenance"),
 ("Optimization scheduling: dirty families, bounded slices, progress kept across restarts (DF27, DF171)", "// 13d4. Optimization scheduling"),
 ("Physical tiers: status and pack movement (`zeros3 tier`)", "// 13e. Physical tiers"),
 ("Content-aware tier policy and rebalance (`zeros3 tier policy|rebalance`)", "// 13f. Content-aware tier policy"),
 ("Remote pack bodies: index stubs, read indexes, planned ranged GETs, page and disk caches, staged offload/recall/collect (`zeros3 remote`)", "// 13g. Remote pack bodies"),
 ("Managed remote repository: registry, protected backup roots, owner fence, backup create/verify/release/restore (DF38)", "// 13g2. Managed remote repository"),
 ("Planned store handoff: seal, verified move, one-way commit (`zeros3 handoff`, DF142)", "// 13g3. Store handoff"),
 ("Handoff inside the serving process: pinned view, held writes, change of store (`handoff move -endpoint`, DF183)", "// 13g4. A handoff inside"),
 ("Streaming object reads (full and ranged GET), verified chunk cache, pipelining", "// 14. Streaming object reads"),
 ("Delta sync client, credentials, and parallel transfer", "// 15. Optional ZeroS3 Delta Sync"),
 ("Bulk logical-chunk transport (v2)", "// 15b-ter. Bulk logical-chunk"),
 ("Recursive directory sync", "// 15c. `zeros3 sync` directory"),
 ("Remote replication (`zeros3 replicate`)", "// 15d. `zeros3 replicate` client"),
 ("Peer-assisted corruption repair (`zeros3 repair`)", "// 15e. Peer-assisted corruption repair"),
 ("Namespace (prefix/bucket) replication", "// 15f. Namespace"),
 ("Copy-on-write namespace fork (`zeros3 fork`)", "// 15g. Copy-on-write namespace fork"),
 ("Snapshots and restore", "// 15h. Durable namespace snapshots"),
 ("Structural diff and inspect (introspection)", "// 15j. Structural object diff"),
 ("Pinned file view of a snapshot: ranged reads and directory export (F46, DF140, DF151)", "// 15l. Pinned read-only file view"),
 ("Bundles read in place, tar streams, online export (DF151)", "// 15m. Bundles read in place"),
 ("Portable archives: many roots over one record set in a self-describing tar (`zeros3 archive`, DF158)", "// 15n. Portable archives"),
 ("Scopes in archives: a bucket or prefix with its retained versions, plan and import (DF187)", "// 15n2. "),
 ("Media sets: an archive on offline media, a catalog on each, selective and delayed recall (`zeros3 archive media|recall`, DF234)", "// 15n3. "),
 ("Portable snapshot bundles (`zeros3 bundle`)", "// 16b. Portable snapshot bundles"),
 ("Delta (thin) snapshot bundles (`zeros3 bundle export -base-snapshot`)", "// 16c. Delta (thin) snapshot bundles"),
 ("Structured representations: optional tar/SQLite/CAR/Merkle storage (Z3-I0)", "// 16d. Structured representations"),
 ("Exact DEFLATE matchers and headers: zlib, Chromium, Go, miniz (DF174)", "// 16d2. Exact DEFLATE matchers"),
 ("Representation-authoritative bodies: pin/representation/delta, closure, revert (Z4-C1)", "// 16e. Representation-authoritative bodies"),
 ("Global representation-graph optimization: closure cost, search, transitions (B6)", "// 16e1. Global representation-graph"),
 ("Joint edit histories: one block of edits for a family, composed on read (DF138)", "// 16e1b. Joint edit histories"),
 ("Edit stacks: long histories of large contents, a segment per version, composed on read (DF154)", "// 16e1c. Edit stacks"),
 ("Region-aware similarity discovery: positional fingerprints, posting index, complementary bases (B7)", "// 16e2. Region-aware similarity discovery"),
 ("Nominations: similar contents of other families for a scheduled slice, by stored sketches (DF192)", "// 16e2b. Nominations"),
 ("Cross-format canonical streams: body references, ZIP replay, canonical graph nodes (B8)", "// 16e3. Cross-format canonical"),
 ("Grouped authority records: group log, tombs, seal indexes, compaction (B9)", "// 16e4. Grouped authority records"),
 ("Reversible executable normalization: ELF/PE parse, Go units, x86 slots, kind 15 (B9)", "// 16e5. Reversible executable normalization"),
 ("Verified decoded-window cache (B9)", "// 16e6. Verified decoded-window cache"),
 ("Deep canonical streams: nested containers, page and block splices, kind 16 (B10)", "// 16e7. Deep canonical streams"),
 ("Windowed and estimated similarity deltas (extracted dcore)", "// 16f. Windowed and estimated"),
 ("ZN7 model container and ggml quantizers (extracted numcore/qcore) and ZN7 authoritative bodies", "// 16g. ZN7 windowed model container"),
 ("Exact Brotli and LZ4 replay (extracted brotliz3/lz4z3): Parquet pages and SST blocks of the hard codecs", "// 16i. Exact Brotli and LZ4 replay"),
 ("Pack protection sets: Reed-Solomon columns, domains, repair (`zeros3 protect`, DF141)", "// 16j. Pack protection sets"),
 ("Metadata generations: a store rebuilt from its domains (`zeros3 protect restore`, DF156)", "// 16j2. "),
 ("Metadata mended in place, and kept beside a store without domains (DF201)", "// 16j3. "),
 ("Recovery files: redundancy for archives and other kept files (DF201)", "// 16j4. "),
 ("Protection classes: what a root asks of the sets of its packs, placement by class, receipts (`zeros3 protect class`, DF232)", "// 16j5. Protection classes"),
 ("Online repair: exact replacement of damaged packs in a serving store, reads decoded from their sets (DF157)", "// 16k. Online repair"),
 ("Sparse volumes: typed generation roots, map tree, extents, overlay runs, volume bundles (DF140, DF148)", "// 16z. Sparse volumes"),
 ("Online volumes: writer sessions, flush log, checkpoints, native API (DF149)", "// 16z2. Online volumes"),
 ("Volumes for block clients: the NBD protocol over a unix socket, in the server and over its API (DF160)", "// 16z3. Volumes for block clients"),
 ("Native file trees: writable maps of inodes, names and extents, handles, host directories, bundles (`zeros3 tree`, DF150)", "// 16za. "),
 ("Branches of a file tree brought together: common generation, three-way merge, conflicts, working copies (`zeros3 tree merge`, DF208)", "// 16za2. "),
 ("Mounts: file trees and snapshots as Linux file systems over FUSE (`zeros3 mount`, DF161)", "// 16zb. Mounts"),
 ("Woven extents, declared layouts of model files, checkpoint groups (`zeros3 checkpoint`, DF162)", "// 16zc. Woven extents"),
 ("Composed objects and transfer of typed roots between servers (`zeros3 compose|transfer`, DF163)", "// 16zd. Composed objects"),
 ("Views of datasets: Parquet columns, arrays by catalog (`zeros3 dataset`, DF172)", "// 16ze. Views of scientific datasets"),
 ("Selections: Parquet files of a view by columns and by facts about row groups, exact bounds, no file written (`zeros3 view open -where`, DF213)", "// 16ze2. Selections"),
 ("Versions of datasets: change feeds, fetches, Iceberg tables of plain directories (`zeros3 dataset changes|fetch|publish`, DF214)", "// 16ze3. Datasets with versions"),
 ("Build caches as generations of a file tree (`zeros3 gocache`, DF175)", "// 16zf. Build caches"),
 ("Action caches: Bazel's HTTP remote cache, results with whole closures of blobs (`zeros3 actions`, DF221)", "// 16zf2. Action caches"),
 ("Disk image histories: qcow2 chains and raw images as volume generations (`zeros3 image`, DF176)", "// 16zg. Disk image histories"),
 ("Ordered streams: append, block index, selected reads, pins, retention, ranges endpoint (`zeros3 stream`, DF177)", "// 16zh. Ordered streams"),
 ("Consumers of streams: receipts proven in any copy, holds with leases, resumption across tiers and restores (`zeros3 stream consume`, DF226)", "// 16zh2. Consumers of streams"),
 ("State of a stream: latest values by key and windows of event time in generations of runs (`zeros3 stream state`, DF225)", "// 16zh3. State of a stream"),
 ("Generations read from afar: S3 names, tensors by coordinates, incremental restores (DF178)", "// 16zi. Generations read from afar"),
 ("Grouped reads: many consumers of one checkpoint generation, each stored byte read once (`zeros3 checkpoint group`, DF216)", "// 16zi2. Grouped reads"),
 ("Captures: the roots of one application at one instant, moved and restored as a unit (`zeros3 capture`, DF179)", "// 16zj. Captures"),
 ("Captures compared, kept under a name of their own, and gone back to as new generations (`zeros3 capture diff|keep|revert`, DF207)", "// 16zj2. Captures compared"),
 ("Workspaces: applications forked as a whole, changes as a file, and brought back by one transaction (`zeros3 workspace`, DF211)", "// 16zj3. Workspaces"),
 ("Tables that move: Iceberg tables checked, cloned, exported and imported at any location (`zeros3 iceberg`, DF215)", "// 16zj4. Tables that move"),
 ("Training corpora: samples with identities, orders, splits and lineage, built by reference from what changed (`zeros3 corpus`, DF218)", "// 16zj5. Training corpora"),
 ("Experiments: a run's checkpoint, corpus and arrays as one capsule, by role, kept as long as it is (`zeros3 experiment`, DF219)", "// 16zj6. Experiments"),
 ("Package sets: Go modules and Python distributions by exact identity, locks as closures, offline export and serve (`zeros3 packages`, DF222)", "// 16zj7. Package sets"),
 ("Software in capsules: images, build caches, what was made of what, standard layouts (`zeros3 release`, DF223)", "// 16zj8. Software in capsules"),
 ("Consumers: a keyed projection of a stream or a change feed, kept with its place as one generation, resumed, checked (`zeros3 consume`, DF227)", "// 16zj9. Consumers"),
 ("Interval collections: BED, GFF/GTF and VCF records on coordinates as tree generations, region reads, exact export (`zeros3 intervals`, DF237)", "// 16zj10. Interval collections"),
 ("Pools: several stores, placement by lineage, verified copies, catalog and recovery (`zeros3 pool`, DF180)", "// 16zk. Pools"),
 ("Replicas: snapshots as differences, checks of what a root needs, mending (`zeros3 replica`, DF181)", "// 16zl. Replicas"),
 ("Decisions: one register of committed generations that a majority of fixed members agrees on (`zeros3 decide`, DF228)", "// 16zl2. Decisions"),
 ("Followers: a bucket a second server serves at the source's generations, reads by generation, resync (`zeros3 follow`, DF230)", "// 16zl3. Followers"),
 ("Scope catalogs: snapshots as committed maps with shared nodes, change logs, transfer by nodes (DF182)", "// 16zm. Scope catalogs"),
 ("Owners: named holders of roots, one owner's view, checkpoints, detach and attach (`zeros3 owner`, DF184)", "// 16zn. Owners"),
 ("Storage accounting: what each owner's roots take (`zeros3 usage`, DF185)", "// 16zo. "),
 ("Budgets: limits and upload slots by scope of the namespace (`serve -budgets`, `zeros3 budgets`, DF186)", "// 16zp. Budgets"),
 ("Transactions: changes of many objects that take effect together (`zeros3 transaction`, `zeros3 rename`, DF188)", "// 16zq. Transactions"),
 ("Restores into a running server: archives, bundles, histories and owners (`archive import -endpoint`, DF191)", "// 16zr. Restore"),
 ("Recovery plans: a store's roots and settings as one file, a restore driven and checked by it (`zeros3 recovery`, DF235)", "// 16zr2. Recovery plans"),
 ("Object versions for S3 clients: IDs, delete markers, deletion by version, ListObjectVersions (DF196)", "// 16zs. Object versions"),
 ("Lifecycle rules of buckets: expiration of objects, versions, markers and uploads, plans (`zeros3 lifecycle`, DF203)", "// 16zs2. Lifecycle rules"),
 ("Change feeds: committed changes of the namespace in order, cursors, snapshots, resync, mirror (`zeros3 changes`, DF224)", "// 16zs3. Change feeds"),
 ("Lifecycle rules of generations: volumes, trees and record collections by age, holds named, plans with released bytes, bounded runs (`zeros3 lifecycle generations`, DF241)", "// 16zs4. Lifecycle rules of generations"),
 ("Container images: a registry over generations of a file tree (`zeros3 oci`, DF198)", "// 16zt. Container images"),
 ("Composition into trees and volumes: ranges of any root by reference, directories (`zeros3 compose ... tree:|volume:`, DF199)", "// 16zu. Composition"),
 ("Derivations: trees made of immutable inputs by declared operators, reused across generations; branch bases kept (`zeros3 derive`, DF238)", "// 16zu2. Derivations"),
 ("File trees on a running server: batches, content by chunks, directory syncs, kept maps (`zeros3 tree -endpoint`, DF197)", "// 16zv. File trees"),
 ("Host systems other than Linux: calls by number, whences, times, names (macOS, FreeBSD; DF202)", "// 16zw. Host systems"),
 ("Transactions that publish generations of trees and volumes: staging, one decision, recovery (DF204)", "// 16zx. Transactions that publish"),
 ("Views: leased read sessions over one cut of many roots, S3 names, reads across members (`zeros3 view`, DF205)", "// 16zx2. Views"),
 ("Stages: transitions prepared, checked, resumed, committed or discarded (`zeros3 stage`, DF206)", "// 16zx3. Stages"),
 ("Disks kept at a generation, changes between any two, RBD streams, changed blocks over NBD (`zeros3 volume checkout`, DF209)", "// 16zy. Disks kept at a generation"),
 ("Patches: differences of contents as VCDIFF files, made from rows, applied to any root (`zeros3 patch`, DF210)", "// 16zz. Patches"),
 ("Tables: snapshots of immutable Parquet files in Iceberg's form, manifests, evolution, catalog (`zeros3 table`, DF212)", "// 16zz2. Tables"),
 ("Arrays: Zarr hierarchies as generations of a file tree, codecs, shards, pyramids (`zeros3 array`, DF217)", "// 16zz3. Arrays"),
 ("Record collections: ordered keys and values in generations, ranges, conditional batches, diff, export (`zeros3 records`, DF236)", "// 16zz4. Record collections"),
 ("Host budgets: cores and memory lent to online exports by S3 activity and the scheduler, streamed patches (DF240)", "// 16zz5. Host budgets"),
 ("Typed record collections: schemas with stable field IDs, canonical rows, projection, evolution (`zeros3 typed`, DF244)", "// 16zz6. Typed record collections"),
 ("Secondary indexes of record collections: generation-bound postings, delta runs, unique batches (`zeros3 records index`, DF245)", "// 16zz7. Secondary indexes"),
 ("Record collections merged by key over a proven base, typed rows, collections and indexes as members of workspaces (`zeros3 records merge`, DF247)", "// 16zz8. Record collections merged"),
 ("Typed queries: expressions, orders, pages and exact aggregates over rows, records and indexes; typed batches, merges and indexes in transactions (`zeros3 records query`, DF247)", "// 16zz9. Typed queries"),
 ("Vectors: dense and sparse fields of typed collections in packed blocks, exact distances, nearest rows, portable files (`zeros3 typed nearest`, DF248)", "// 16zz10. Vectors"),
 ("Vector indexes of record collections: a flat graph on codes bound to one generation, tail, twins, exact distances from the rows (DF249)", "// 16zz11. Vector indexes"),
 ("Nearest rows that a predicate selects: exact, or a walk through the predicate's part of a graph (`zeros3 records nearest`, DF250)", "// 16zz12. The nearest rows"),
 ("Vector collections: staged loads, life and measured recall of vector indexes, queries over rows and vectors, generations compared (`zeros3 vectors`, DF251)", "// 16zz13. Vector collections"),
 ("Cells: vector indexes whose pages are read in few steps, for stores larger than memory or far away, reads asked for together (`zeros3 vectors index-build -kind cells`, DF252)", "// 16zz14. Cells"),
 ("Compact vector indexes: cells of rows, codes of 1 to 8 bits with sure and likely bounds, exact distances from the rows (`zeros3 vectors index-build -kind quant`, DF253)", "// 16zz15. Compact vector indexes"),
 ("Vector indexes at scale: builds in parts that go on where they were cut, beside an index that answers; repair of links, packing (DF254)", "// 16zz16. Vector indexes at scale"),
 ("Vectors in tiers: ways to an answer priced by where the content is, complete answers by codes, budgets of remote reads, vector snapshots (`zeros3 vectors`, DF255)", "// 16zz17. Vectors in tiers"),
 ("Relations: typed batches over record collections, tables and Parquet files, expressions, scans (`zeros3 relation`, DF256)", "// 16zz18. "),
 ("Relations joined, grouped, made distinct and ordered within a budget of memory, spilling (`zeros3 records relate`, DF257)", "// 16zz19. "),
 ("Query plans: samples and leaf facts by digest, joins, orders of joins, late fields, learned prices (`zeros3 records plan`, DF258)", "// 16zz20. "),
 ("Queries in a part of SQL over collections and tables at one instant: text, plans, streamed and kept answers (`zeros3 sql`, DF259)", "// 16zz21. "),
 ("Property graphs: vertices and edges of their own identity, both directions, keys and labels under one root, loads, checks (`zeros3 graph`, DF260)", "// 16zz22. "),
 ("Adjacency: the edges of a graph by their ends, outgoing and incoming, in compressed pages bound to one generation (`zeros3 records adjacency`, DF261)", "// 16zz23. "),
 ("Traversals: what edges reach, shortest paths with exact witnesses, walks of patterns (`zeros3 traverse`, DF262)", "// 16zz24. "),
 ("Graph patterns in SQL over declared and native graphs, joined with tables; forks, merges, archives and GraphML of graphs (`zeros3 sql -graph`, `zeros3 graph fork|merge|archive|build|graphml`, DF263)", "// 16zz25. "),
 ("CLI dispatch, HTTP server/startup, and main", "// 17. Lifecycle / main"),
 ("Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)", "// 18. Declared sources"),
]
TESTS = [  # (header prefix) in the order of the Test map rows
 "// Shared test helpers", "// Store / format tests", "// SigV4 tests", "// CRC32 tests", "// End-to-end HTTP tests",
 "// M2: Bucket tests", "// M3: CDC/dedup evidence", "// M3: CopyObject", "// M3: single-range GET", "// M5-B: Multipart upload tests",
 "// Presigned URL (SigV4 query-string", "// M5-C: internal object version history", "// History retention (prune)", "// M5-D: ListParts",
 "// M6 -- Optional ZeroS3 Delta Sync", "// M6C -- recursive directory sync", "// M8A: remote-to-remote", "// M8B: peer-assisted corruption repair",
 "// M8C: prefix/bucket namespace replication", "// M8D: copy-on-write namespace fork", "// M8E-A: durable namespace snapshots",
 "// M8F-A: atomic conditional PutObject", "// M8G-A:", "// M8H-B1/B2", "// P1-A: Environment-variable credentials",
 "// Streaming ingest: ordinary PutObject", "// Streaming reads and aws-chunked SigV4", "// Z2-03: packed CAS", "// Z2-04: pack-aware gc",
 "// Z2-05: adaptive pack compression", "// Z2-06: scalable packed-chunk locator", "// Z2-07: bulk logical-chunk transport",
 "// Hot/warm/cold physical pack tiers", "// Z2-09: GetBucketLocation", "// Content-aware tier policy and rebalance",
 "// Z2-11: grouped loose-CAS publication", "// Portable snapshot bundles (section 16b)", "// Z2-13: locality-aware pack layout",
 "// Z2-14: delta (thin) snapshot bundles", "// Z2-15: stream-native direct pack ingest",
]
if p.endswith("_test.go"):
    start = next(i for i, l in enumerate(L) if l == "// Test map")
    rows = [i for i in range(start, start + 120) if re.match(r"^//\s+\d+\s+\S", L[i])]
    assert len(rows) == len(TESTS), (len(rows), len(TESTS))
    for r, pre in zip(rows, TESTS):
        d = re.match(r"^//\s+\d+\s+(\S.*)$", L[r]).group(1)
        L[r] = "//   %6d    %s" % (find(pre), d)
    open(p, "w").write("\n".join(L))
    sys.exit(0)
start = next(i for i, l in enumerate(L) if l == "// Source map")
end = next(i for i in range(start + 2, len(L)) if L[i].startswith("// ===="))
rows = [i for i in range(start, end) if re.match(r"^//\s+\d+\s+\S", L[i])]
first, last = rows[0], rows[-1]
out = []
for d, h in ents:
    n = 1 if h is None else find(h)
    out.append("//   %6d    %s" % (n, d))
# the table header lines sit above the first row; replace rows only
assert last - first + 1 == len([i for i in range(first, last + 1)]), "rows are contiguous"
L[first:last + 1] = out
open(p, "w").write("\n".join(L))
