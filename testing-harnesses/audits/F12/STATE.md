# F12 — Engine architecture, technical debt and implementation quality · STATE

- State: **closed: LIMITED** (claimed 2026-12-03T07:12:59Z, closed 2026-12-03)
- Run token: `a5bf3ac5c9db507d3b14c6a954edc852`
- Lease-until: released
- Audit branch base: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close: DF26_EFFECTIVE on research/next)
- Audited source (primary): `e8e86c5` (DF27 close: DF27_SCHEDULER_EFFECTIVE; engine zeros3.go identical to the qualified `fcc250c`)
- main at claim: `2ac9caba60cc050a595cefef7b791aa718803c0e` (not touched)

## Completed
- Read 00_CAMPAIGN_START.md and F12_ENGINE_ARCHITECTURE.md in full; verified DF26 terminal close (6e24966) and DF27 terminal close (e8e86c5) on origin/research/next.

- Source inventory at e8e86c5 (code/srcmap, Go AST, read-only): raw/srcmap/{funcs,globals,env,sections,calls,refs}.tsv. 4,195 functions, 76 sections, 465 package-level vars (95 mutable config values, 13 function hooks), 47 env reads.
- **F12-001 published** (CONFIRMED, MEDIUM): a DF27 slice scoped to one family (5 nodes) costs about as much as an unchanged whole-store pass and grows with the store: CPU 0.10/0.22/0.79/3.03 s and 2.5/8.9/35/140 MB read at 64/256/1024/4096 contents (raw/slice/scale.jsonl, pilot.jsonl). Profile: 89-91% of the slice is rgGraph.extRefs -> physChunk -> packPriceLen, i.e. every out-of-scope raw chunk is read and DEFLATE-6 compressed again to price it; 62% of an unchanged whole pass is the same pricing via addCurrent/cdcOpt (raw/slice/profile/).
- **F12-002** (CONFIRMED, LOW): after Store.Close the remote disk-cache files stay open until GC and the client's HTTP connections stay up (raw/lifecycle/close_remote_unpatched.log); the client lives in a process-global map keyed by path and Close only deletes the entry.

- **Patches** (patches/README.md): F12-001.patch (content-addressed price memo) cuts the unchanged one-family slice at 4096 contents from 2.71 s / 139 MB to 0.32 s / 4.4 MB with identical plans (differential test); F12-002.patch makes Close release cache handles and connections. Both `git apply --check` OK on a clean e8e86c5 worktree; focused tests pass (raw/patch001, raw/patch002). Full suite NOT RUN.
- **F12-003** (CONFIRMED observation, LOW): identical plan-only passes on an unchanged store report objectives that differ in the last bits (2 distinct values in 20 runs, spread 9.3e-10; plans identical) because rsum/wsum are accumulated incrementally in a run-dependent order (raw/determinism.log). Decision impact UNCONFIRMED: most acceptance tests use margins, a few compare exactly.
- **F12-004 published** (CONFIRMED, MEDIUM): the remote disk page cache keeps one open file per remote object until the object is evicted by bytes, so at the default 1 GiB bound it may hold up to 65,504 handles (16 KiB pages). One page from each of 8,000 objects held 8,000 handles; 21,000 objects exhausted this process's 20,000-handle limit and an unrelated file open then failed with "too many open files" (raw/lifecycle/diskcache_handles*.log). Preconditions: remote offload in use, sparse reads across more remote objects than the handle limit allows (about 160 GB of default 8 MiB bundles here), nofile limit below about 65,500. Packs by contrast are capped at 256 handles. Shown at the cache with real engine code, not on a real remote or the HTTP path.
- Race run of the F12-001 patch: 5 focused tests PASS under -race, no race reported (raw/patch001/focused_race.log); this does not prove the absence of races.

- **F12-005..F12-008** (LOW): source map omits the 19,000 lines after main; about 640 unreferenced lines (name-based); duplicate level-6 DEFLATE pools and helpers; process-wide mutable configuration and a path-keyed remote client.
- **F12-004 patch** (patches/F12-004.patch, stacked on F12-002): at most 256 open cache files, pages read back intact, accounting exact; clean-worktree check and focused DF22/DF23 tests pass.
- Deliverables written: README.md, REPORT.md (interaction map, duplicates, complexity, ADRs, ranked DF29-31 plan, coverage), METHOD.md, REPRODUCE.md, raw/RECEIPTS.md.

- Race run of F12-002 + F12-004 on the focused remote set (TestDF22|TestDF23 and both F12 tests): ok in 449 s, no race reported (raw/patch004/focused_race.log); this does not prove the absence of races.

## Close
- Verdict **LIMITED**: optimizer pass, DF27 scheduler, remote client lifecycle and disk cache, cache and codec-helper duplication, and the whole-file inventory are concluded; ingest, journal, locator, GC/repair, replication and HTTP paths were inventoried, not reviewed. Full suite NOT RUN. No CRITICAL or HIGH finding.
- Left for others: apply or reject the three candidate patches (DF29), the DF30/DF31 plan in REPORT.md, and the uncovered paths above.

## Decisions (owner away; recorded here)
- Primary source e8e86c5 (DF27 close) rather than a477f50 (F7-F10): DF27 closed before this claim and F12 must assess the DF27 scheduler; F11 runs on the same pin.
- Test binaries are local: f12.test = e8e86c5 + code/zeros3_f12_slice_linux_test.go (+ close overlay); sha256 recorded per receipt. f12p.test = e8e86c5 + F12-001.patch + slice overlay (sha256 fa6dc33ccc74733187164eecc40e7ae27e2f0d730562a6a58042a503caefa989).
- F12-001 patch keeps the engine's own pricing and only memoizes it (smallest safe change); the larger change (do not price out-of-scope references at all) is left to the plan because it changes the solver's model.
- Verdict LIMITED rather than COMPLETE: the covered paths are concluded, but F12's full flow map (ingest, locator, GC/repair, replication) was only inventoried, not reviewed.
- F12-004 patch is stacked on F12-002 because both change the same disk-cache functions; DF destinations follow F12's own DF29-31 plan.
- Plan comparison in the differential test rounds floats to 12 significant digits, since the unpatched engine itself varies in the last bits (F12-003); exact comparison would be a false failure, not a weaker test of the patch.
- Owner runs the campaign as separate tasks; this run does F12 only, alongside an F11 task on shared compute. Heavy timing runs are kept separate and co-location is disclosed.
