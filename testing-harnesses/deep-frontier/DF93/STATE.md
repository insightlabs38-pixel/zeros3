# DF93 state

- Owner token: df93-677c64bfd18c (contributor; partner DF92 on research/df92, integration research/df92-93-integration owned by DF92).
- Baseline: research/next 9bbd2c9effb105864808a303958a8ee83587a633 (DF91_COMPLETE; DF89_DF90_INTEGRATED at 690e79c4; DF91 lease released; authority PASS on 6d79c801, fast PASS on fd69d774 which differs only by a test-only fix).
- Lease: RELEASED at DF93_READY.
- Status: DF93_COMPLETE (integrated by DF92: DF92_DF93_INTEGRATED on tested tree 7c9f1412, fast and authority PASS; see DF92/STATE.md and DF92/raw/integration-*). Was DF93_READY. Candidate = the research/df93 commit carrying this line (immutable). Engine and tests are frozen at 7623d038 (zeros3.go blob 1f64b4ab); later commits add receipts and docs only.

## Handoff to DF92 (integrator)

- Engine paths changed: queryChunkRootMembership + readVerifiedManifestRows (replace computeChunkRootMembership), handleReachabilityQuery (reachQuerySlots), snapshotMemo root tables (snapMemoPut carry-over, snapMemoAttachRoots, scanSnapshotRoots, Store.snapRootBytes), reachabilityScanOpts (reachOpts.snapRoots, pre-sized steps), reachabilityResult.authListed set in newAuthReachCtx and used by authorityStorage, diffObjects/inspectObject (concurrent reads), buildObjectDiff (one map). No format, wire or GC-policy change.
- Generated artifacts: source map (testing-harnesses/z4/c1/srcmap.py zeros3.go) and rgProducerSource regenerated on 7623d038 (producer sums unchanged). Regenerate both after merging (ZEROS3_PRODUCER_UPDATE=1 go test -run TestDF45ProducerIdentity).
- Merge hot spots if DF92 touches them: the snapshot section of reachabilityScanOpts, newAuthReachCtx, authorityStorage, scanChunkFilesTbl callers in computeStats.
- Inventory reader interface: DF93 adds none and did not change physical enumeration. Stats consumes it through scanChunkFilesTbl(rr.tbl), scanManifestFiles(rr.ReferencedManifests), tmpBytes, packUsagesLive/fillSegmentSummary, repRootBytes and authorityStorage (authRecordBytes per record, fileSizeOrZero(chunkPath) per component). Measured seams for a verified DF92 inventory: walkFileBytes 28% of loose and retire-all stats CPU; per-chunk existence stats (checkChunksProven, 7% loose) and per-component sizes re-stat files the walk lists.
- New root tests: zeros3_df93_test.go (7 tests, none skips, each <1 s, pass in the retire-all lane; no skip-policy entry needed). Lab files are .txt under code/ (tag df93lab), not in root discovery.
- Combined affected regression suggestion: TestDF93* plus the names in raw/focus-native.txt (inspect, diff, stats, snapshot catalog/memo, DF48/49/82/89 scan users, M8G, FB02), native and ZEROS3_G1_RETIRE_ALL.
- Representative workload: code/ab.sh with 'DF93_N=20000 DF93_BIG=64 DF93_SNAPS=8 DF93_REPS=3' (query ~0.08x, stats ~0.43x of pin) and 'DF93_LOOSE=1 DF93_N=5000 DF93_BIG=32 DF93_REPS=3'; binaries built with -tags df93lab after copying the lab .txt to the root.
- Not run by DF93 (policy): validate.sh fast/authority (integrator), authority-race, broad race, root, qualify.
