# DF234 state

- Status: ACTIVE. Contributor slot 3 of group DF232-DF235 (DF235 integrates, qualifies and publishes).
- Owner token: df234-1490d62d94e8. Lease until 2026-12-27T15:13:29Z.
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
- Remaining: supplementary (settings in history roots of archives), measurements, report, READY.
