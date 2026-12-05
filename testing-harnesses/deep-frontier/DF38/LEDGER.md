# DF38 ledger

## Pins (read at claim, 2026-12-04T22:57Z)
- research/next c5cf669 (DF37 close, DF37_PARTIAL; tested d168103a, engine sha256 24a0756a, production binary b4bb983f).
- main 2ac9cab (frozen, unchanged). audit/df-f7-f14 4e8644d (F19 close). audit/dot 45d33f9 (MA31 checkpoint).
- Go 1.27.0 (go.mod). Run token 5b595953c1243d889464bcd4632ace36; claim eccf102.

## Phase A receipts
- A1 F8 E2 on the DF37 binary (b4bb983f, rebuilt reproducibly from c5cf669): oracle ok=4 bad=2 (k000, k001),
  verify -deep FAILED (raw/a1_e2_fscopy_df37.txt). F8-002 = F18-006 = F19-011 reproduced at DF37.
- A1 F8-001 (eacces, nosidecar, magic) and F14-001 X3 (one, all; fresh process, no cache): collect refuses,
  0 deleted, 6/6 remote objects kept (raw/a1_f8001_f14001_df37.txt). First eacces run failed only because the
  binary sat in a 0700 directory; rerun from a world-readable path.
- Deletion paths in the engine: `remoteCollect` (CLI `remote collect` and `maintRemote`; the only payload DELETE),
  `abortStaleUploads` (multipart aborts, payload keys only), `upload` aborting its own failed multipart. No other
  route deletes, overwrites with other bytes (keys are content-addressed) or reuses a remote object.
- Docs: OPERATIONS.md recommended "bucket versioning or retention longer than your backup retention" — inaccurate
  for the engine (plain GET after a delete marker is 404; no versioned GET). Corrected in DF38.

## Dot (read-only, 45d33f9)
- Severity census: 1 HIGH (MA17-001, integrated in DF34), 4 MEDIUM (MA30-001/002 integrated DF36; MA29-001 deferred
  DF37, opt-in representations; MA30-007 unvalidated), 1 UNRATED hypothesis, 241 LOW performance. No CRITICAL and
  no finding against remote collection or backup invariants. Disposition: no Dot patch in DF38; handed to DF39.
- Recheck before close: audit/dot moved to e64128b0, then be053339 (MA31-MA35, LR21-LR24, its own agent): 39 new LOW rows and
  MA30-001 MEDIUM (already fixed), all on representation paths; still no CRITICAL and nothing on remote/backup.

## Decisions
- D1 Single serialized owner per repository; no distributed lock or lease (DESIGN §5-6).
- D2 Remote registry (one mutable object, conditional writes) + immutable root manifests; protection is per
  whole object key; bundles kept whole.
- D3 Unmanaged remote stores keep offload but lose collection until `remote manage -init` (fail closed).
- D4 Roots never expire; release is explicit. Grace stays crash hygiene only.
- D5 Legacy stores with payload get a collection hold unless the operator adopts copies or confirms none exist.

## Phase B-D receipts (frozen rules: FROZEN.md, pushed c2b47cab before the lanes)
- C1 F8 E2 managed, real binaries, grace 0s and 1s: create 6 objects/7,207,104 B verified, no payload PUT; collect
  kept_protected=2, deleted none; reader restore oracle 6/6 + write 403 + verify -deep OK; local restore 6/6 with
  the remote endpoint stopped + verify -deep OK (raw/c1_e2_managed_grace*.txt). Online maintenance:
  TestDF38OnlineMaintenanceCollect (protected kept at grace 0; reclaimed after release; reader never collects).
- C2 (raw/c2_controls.txt): unmanaged store -> collect refused, `cp -a` copy reads 6/6. Managed store copied with
  `cp -a` -> the original collects 2 and the copy reads 4/6 (the documented warning holds); the copy itself refuses
  collect (location binding).
- C3/C4/C8/C9 TestDF38OverlappingRootsRelease, BundleRetainedWhole, OwnerRestore, ManagedBackupSurvivesCollect.
- C5 crash tables: create (7 hooks), release (4), init (2), takeover (3); every rerun converges, and no committed
  root's body is ever deleted.
- C6 TestDF38CollectFailsClosed (11 damage cases), CollectRemoteFaults (5 proxy faults), CollectLostUnprotectedStub
  (F14-001 on a managed owner); TestF8*/TestF14* unchanged and passing.
- C7 TestDF38RolesAndCopies, UnmanagedRefusesCollect; serve and backup create/collect serialized by the store
  lock (raw/c7_serialize.txt).
- C10 (raw/c10_old_binary.txt): DF37 binary refuses the managed store, artifact and both restores on verify,
  gc, collect, prune and serve. Its only effect is an empty LOCK file created before the feature check. It reads
  a legacy offloaded store 6/6, verify -deep OK.
- C11 four fuzz targets, 60 s each, 1.25M execs total, no failure (raw/c11_fuzz.txt); TestDF38ArtifactTamper,
  RegistryValidation.
- C12 five mutants, each killed by a DF38 test (raw/mutants.txt).
- E1-E5: raw/e1_e4_economics.txt and raw/e5_metadata_scale.txt (summary in README).

## Engine changes after the confirmation lanes opened (all inside DF38's design; no rule change)
- Release tombstones capped at 4096 (registry size bound).
- `parseBackupRecord` split from the file read (fuzzable); `remoteProtectedSet.merge` split out (measured as is).
- `manageInit` fires the registry-put test hook; the redundant pending branch in `remoteRoleCheck` was removed.
- CLI error labels name `remote backup <cmd>`.

## Phase E
- Q1 strict root-qualify PASS, final run 20261205T002533Z: 2209 tests, 1963 pass, 246 policy skip, 0 failing; +23 vs
  DF37, 0 removed. Run 1 refused 2 unregistered opt-in skips (fixed with exact policy entries); run 2 failed once on
  pre-existing TestP1B_CrashMatrix_ConcurrentGroups (acknowledged, raw/p1b_flake.txt). Race subset 0 failing.
- C1/C2/C10 binary lanes rerun on the frozen engine: identical results.

