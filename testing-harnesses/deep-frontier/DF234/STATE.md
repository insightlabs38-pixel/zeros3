# DF234 state

- Status: DF234_READY. Contributor slot 3 of group DF232-DF235 (DF235 integrates, qualifies and publishes).
- Owner token: df234-1490d62d94e8. Lease RELEASED at the DF234_READY commit; renewal stopped.
- Baseline pin: research/next 7db1c913ced50870e3048604b6803d92802b3aa4 (DF228_COMPLETE DF229_COMPLETE DF230_COMPLETE DF231_COMPLETE DF228_DF229_DF230_DF231_INTEGRATED, all leases released), source 9f5c2e63, engine blob e68faa8b5e37c816c6b4fdae4d019df7b51361c5.
  Pin gates (DF231 raw/gate.txt): fast PASS 201 s (run 2, after a test-only fix), then authority PASS 1020 s, on 9f5c2e63.
- Predecessor slot DF230: READY c1eacd5e, released, integrated at the pin. No recovery needed.
- Supplementary (owner, DF234 only): preserve bucket versioning settings and lifecycle rules through archives and bundles, with compatibility and explicit feature fencing.
- Cost map (read on the pin): archives (15n) are one tar, metadata before content blocks, index after; `protect -to` (16j4) cuts any file
  in K+M pieces, data pieces are contiguous runs of it, none says what it holds, and any use needs the whole file rebuilt from K.
  Scope histories carry versioning and rules only live (DF230); archives drop them. Bundles hold snapshots, volumes and trees, no bucket.
- Compared: (a) a recall tier for S3 objects (RestoreObject over remote packs: overlaps DF241's lifecycle transitions); (b) per-root
  archives split by size (no redundancy, a shared extent goes to every split); (c) selected below.
- Selected: **media sets** (section 15n3): each medium is a tar with medium.json, the archive's bootstrap (all bytes outside content
  blocks), the unchanged recovery piece and the digests of every slice. Any one medium lists the archive and plans any root; content
  is read from its column or decoded from K others, else refused naming the media. `archive recall -job` stages a root's slices medium
  by medium, durable and proven, -lost rebuilds; the job dir is then a source. Invariant: what is read from media is byte for byte the
  archive file (its SHA-256 is the set ID); pieces stay readable by older builds. Seam: DF232/DF233 own pack protection and repair.
- Candidate: ac3c3b617bd78ad87a77f87ecf7d2c9d3a7479df, engine blob 76c193c92ffcf46ba8b225bec2a5713c59eac423, tests zeros3_df234_test.go
  dd22b71c, lab zeros3_df234_lab_test.go 7da20955 (tag df234lab). The READY commit adds only DF234's records.
- **Taken:** section 15n3; commands `archive media`, `archive recall`; medium format zeros3-medium 1 (magic `zeros3-m`, files NAME.mNN.tar);
  recall dir files recall.json, medium.json, bootstrap.bin, slices.bin, col-NN.bin, done-NN.bin; archive feature `settings`;
  archiveRoot `versioning`/`lifecycle`; ownRow `versioning`/`lifecycle`; bundleSrc; errMediaMissing; hook recall-batch-durable.
- **Changed shared code:** protectFile -> protectFileWrapped (piece offsets, file sizes in Written), openBundles (media and recall dirs),
  verifyArchives (counts view files), scopeState.describe, loadScope, scopesAfterImport (scopeSettings offline), KeepVersions,
  SetLifecycle, ownFenced (attaching variants), ownCheckpoint, ownAttach, runArchive (media, recall, repair from media, import of a job),
  Python reader features, archive README text; docs OPERATIONS; srcmap.py row.
- For the integrator: regenerated here: source map (toc_check PASS). Not regenerated: producer source sums, test costs (raw/tests.txt).
- Not run, by assignment: fast, authority, any blanket gate. Nothing pending.
