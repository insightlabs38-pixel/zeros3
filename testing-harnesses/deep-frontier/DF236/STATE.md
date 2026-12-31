# DF236 state

- Status: ACTIVE (continued from handoff checkpoint f4c4856c by a new DF236 thread, same owner token). Contributor slot 1 of group DF236-DF239; DF239 integrates, qualifies and publishes.
- Owner token: df236-64c5bce04e0b. Lease claimed 2026-12-27T16:29:50Z, expires 2026-12-31T23:40:00Z (renewed by commits on research/df236).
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
- Interruption: the session stopped at a platform usage limit 2026-12-27T17:18Z and resumed 2026-12-31T20:00Z; by the owner's
  instruction (2026-12-29) the work continues in a new thread from this checkpoint. Lease renewed here for that hand-over; the
  owner token is the one above.

## Handoff

Finished (in this checkpoint, all tests pass, raw/tests_wip.txt; candidate source is zeros3.go of this commit):
- Section 16zz4 in zeros3.go (before "17. Lifecycle / main"): RecordsRoot format (records/<uuid>/<gen>.zrc, ZS3RECRT), map kind
  recMap ("ZRN1" nodes of ftMapKind, no overlay runs), values inline (<= recInlineMax 1 KiB) or CDC chunks with SHA-256; feature
  "records" registered (unknownFeature list, authority-revert keep list, repairLevels).
- RecordsCreate/Fork/Commit (conditional batch: absent/present/if_sha256, expect head, bounded ops/bytes), Get, Scan (range, prefix,
  reverse, after, limit, values), Diff (by shared subtrees, across collections), Retain/DeleteGeneration/Delete, Export/Import
  (self-checking file, incremental from a base, -as-new), recordsOp + handleRecords (/_zeros3/v1/records/), CLI `zeros3 records`.
- Reachability hooks: captureRecords in captureVolumes, recGeo in volParse/eachNode/newMapAhead/volRootRefsAt, usage typedRoots and
  usageDirectory, handoffKnown, protMetaClass/protectCapture/mendJudgeAt/mender.absent/protectRepairGone, RecordsRootCount in
  reachability, verify, gc and their text output. Docs: OPERATIONS "Record collections", STATUS format rows and feature.
- Tests zeros3_df236_test.go: Model, BatchConditions, Lifecycle (offline gc), Export, Server, Online (maintenance race), Crash,
  Mend (DF201), FuzzDF236Decode (seeds only so far). Lab zeros3_df236_lab_test.go (tag df236lab), result raw/lab.txt.

Lab so far (raw/lab.txt, same host, interleaved arms): repo history (60 commits, 97.8 MB put): disk rec 98.3 MB vs obj 103.0 MB vs
file 106.5 MB; per sparse generation rec grows 9.1 KB median vs obj 15.9 KB vs file 145 KB, 2.0 ms vs 18 ms vs 229 ms. Orders (50k
rows, 28 gens): rec 29.8 MB vs obj 89.4 MB vs file 64.6 MB; point get 10 us vs 106 us; scan of 1000 0.5 ms vs 98 ms. Export of the
whole repo history 98.1 MB in 0.33 s, import 0.32 s; diff of adjacent generations reads 6 nodes. Measured negative: after
retain -keep 1 and two online passes, rec (default and 2 KiB nodes) settled to ~30 MB on orders while rec-16k and file settled to
2.9 / 7.4 MB: dead small nodes in segments are not reclaimed by those passes; investigate (repack thresholds for segments, or node
size default) before reporting.

Half-done / next steps:
1. Diagnose the settled-bytes negative above (orders arm, disk-last): which records stay (segments vs packs), whether more passes or
   repack options reclaim them; fix if contained (e.g. node size bounds, segment reclamation) or report precisely.
2. Run FuzzDF236Decode briefly (-fuzztime 60s) and a targeted race run of TestDF236RecordsOnline/Model (-race); record in raw/.
3. Interop/external reader on local data: e.g. a small python script in code/ that reads an export file and checks digests.
4. Targeted existing tests for touched paths (a small named set: DF150 lifecycle, DF182 catalogs graph, DF201 EveryFile, DF49
   graph usage, handoff known-entries), receipts with elapsed time in raw/; no validate.sh.
5. Write README.md (25-50 lines), IDEAS.md, code/lab.sh; costs of the 9 new tests for the integrator; review the final diff and
   identity (insightlabs38-pixel author and committer, no trailers).
6. Push DF236_READY with pin, candidate and source hashes, evidence, lease RELEASED; reply "Done:" in the DF236 thread.
