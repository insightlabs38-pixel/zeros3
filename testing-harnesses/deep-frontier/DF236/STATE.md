# DF236 state

- Status: ACTIVE. Contributor slot 1 of group DF236-DF239; DF239 integrates, qualifies and publishes.
- Owner token: df236-64c5bce04e0b. Lease claimed 2026-12-27T16:29:50Z, expires 2026-12-27T18:03:40Z (renewed by commits on research/df236).
- Baseline pin: research/next b811b52aa4a26b1c205571c9ff08f15621f937ce (DF232_COMPLETE DF233_COMPLETE DF234_COMPLETE DF235_COMPLETE
  DF232_DF233_DF234_DF235_INTEGRATED, all leases released; DF235 gates fast PASS 569 s, authority PASS 2325 s on 7151b02b, engine 1baf52ab).
- Predecessor slot DF232: DF232_READY b27dfd8d, released, integrated in the pin. No recovery needed.
- Cost map (pin, source read): ordered keys exist only as private maps: file trees (16za) and scope catalogs (16zm) share one
  content-defined node map (ftMapKind) whose cuts follow the keys, so equal contents have equal trees; DF225 keeps latest values of a
  stream as runs of objects, derived and rebuilt, not written. A consumer with records today puts an object per key (ranges by
  ListObjectsV2, a generation is a snapshot of the bucket: no atomic batch beyond DF188's transaction, no point read at an old
  generation, no diff between two) or rewrites one file per generation (all bytes again per change).
- Compared: (a) record collections: typed generation roots over that shared map, opaque keys and values, ranges, bounded atomic
  batches with conditions, history, fork, diff, portable export; (b) database page snapshots (SQLite images as volume generations):
  volumes and DF176 images already keep pages; no consistent-snapshot API without cgo, no sqlite3 here; (c) LSM sorted runs
  ingested as SSTs: DF225 already keeps runs, and runs keep what they replace reachable. Selected (a).
- Selected scope (section 16zz4, `zeros3 records`, /_zeros3/v1/records): records/<uuid>/<generation>.zrc roots over a new map kind
  (nodes "ZRN1" of ftMapKind, no overlay runs); values inline or as CDC chunks with their SHA-256; batch of puts and deletes with
  conditions (absent, present, value digest) and an expected head, one generation per batch; get and scan at any generation, by
  range and prefix, both directions; diff of two generations by shared subtrees; fork; retention; reachability, live graph,
  verify, handoff, usage; export/import of a collection's history as one self-checking file (incremental from a base).
- Baseline to price: object per key (PUT, ListObjectsV2, bucket snapshots), one file per generation, a file tree with a file
  per key; persistent bytes and metadata, foreground time, export/restore, retention.
- Invariant: a generation's content commitment (its map's reference) is a function of its records alone; every committed batch
  is all of a generation or none; a record reads back exactly at every retained generation; nothing a retained generation names
  is collected.
- Seam for DF239: archives (15n), transactions over typed roots (16zx), owners and captures take collections at integration;
  DF237 (graph/interval) may key its collections on the same map kind.
