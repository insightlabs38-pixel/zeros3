# DF230 state

- Status: DF230_READY. Contributor slot 3 of group DF228-DF231 (DF231 integrates, qualifies and publishes). Report: README.md.
- Owner token: df230-2e5a972cbd35. Lease RELEASED at the DF230_READY commit; renewal stopped.
- Baseline pin: research/next b6d507fdf0a1e8ef82d2e7e3de214e8a8badee58 (DF224_COMPLETE DF225_COMPLETE DF226_COMPLETE DF227_COMPLETE DF224_DF225_DF226_DF227_INTEGRATED, all leases released), source 4c1aa793d, engine blob e53ae50caa87e9a1232c86e26fa788751562dcb4.
  Pin gates (DF227 raw/gate.txt): fast PASS 296 s, then authority PASS 1221 s, on 4c1aa793.
- Predecessor slot DF226: READY f39101a1, released, integrated at the pin. No recovery needed.
- Supplementary (owner, DF230 only): preserve bucket versioning configuration and lifecycle rules during replication, follower initialization and state transfer.
- Cost map on the pin (read, not run): DF181 replicas move capture series of snapshots (whole descriptor per generation,
  only current objects, no versions or bucket settings); DF183 handoff moves a whole store once; DF205 views are leased cuts of one
  server; 15f `replicate -recursive` copies current objects with new manifests (version IDs change), no deletes; DF224 feeds give
  every committed change with identities, but `changes mirror` writes a directory; DF191 histories carry versions with IDs but
  not versioning or lifecycle (DF196/DF203 limits). No second server can serve a bucket's reads at a declared source generation.
- Compared: (a) generation routing over DF181 replicas (exists in part: a view by commitment on a replica; catch-up per capture,
  no versions); (b) durable rejoin after DF183 handoff (one-shot, little reader value); (c) selected below. DF228 owns the
  decision register (its 16zl2); DF229 custody; DF231 owner scope.
- Selected: **read-only bucket followers** (new section 16zl3, `/_zeros3/v1/follow`, `zeros3 follow`). A second server applies a
  source bucket's change feed commit by commit with the source's own identities (manifest bytes, version IDs, archived rows,
  markers, prunes, bucket versioning and lifecycle), keeps a durable follower record (source store, cursor, generation =
  source seq through which every commit of the bucket is applied, confirmed time, verified checkpoints), initializes or
  resyncs from the source's scope history at one commit (now with versioning and lifecycle), refuses client writes and does
  not run lifecycle itself. Reads: plain reads carry the generation (state includes every commit up to it); min generation
  (read index: latest-confirmed via the source head), max staleness (stale-but-exact), unavailable as 503, never older.
  Exact cuts: a view of a followed bucket records the generation it shows. Check: digests of scope state at one generation.
- Invariant: a follower never serves or claims a generation whose commits are not all applied; a state it shows is one the
  source had at a commit (a transaction as a whole); identities equal the source's.
- Seam: min generation is an input any authority can give (DF228 register's committed generation); DF231 owner scope.
- Candidate: 5c8f37069dc896cfd25d4feba7b3c1803f0ba975, engine blob 9997238c7f6626aebb6297a03940635747c98855, tests zeros3_df230_test.go fbb16ab3,
  labs zeros3_df230_lab_test.go 84633ed7 (tag df230lab), zeros3_df230_ab_test.go f59204fe (tag df230ab). The READY commit adds only DF230's records.
- **Taken:** section 16zl3, `/_zeros3/v1/follow`, discovery `follow`, command `follow`, root dir `followers/`, headers X-Zeros3-Follow-*,
  -Min-Generation, -Max-Staleness, -Generation-Wait, codes GenerationUnavailable, FollowConflict, FollowContentGone, FollowerReadOnly, ViewMember
  follow_store/follow_generation, rootCommitReq.replaces, ChangeObject manifest/archived_at/reason, historyHead versioning/lifecycle. No store feature,
  record type or journal format.
- **Changed shared code:** runRootCommits, changeEventsOf/changeArchived and changesSnapshot rows, scopeNow/scopeState/encode/decodeHistory,
  HistoryImport (scopeSettings), scopeClosed, Transact's fence, ApplyHistoryPrune, lifecycles(), viewFill, ServeHTTP route and gate, s3ErrorStatus,
  volErrorCodes, discovery, store open (followLoad), handoffKnown, protMetaClass; docs PROTOCOL/OPERATIONS; srcmap.py row.
- For the integrator: regenerated here: source map (toc_check PASS). Not regenerated: producer source sums, test costs (raw/tests.txt has times).
- Not run, by assignment: fast, authority, any blanket gate. Nothing pending.
