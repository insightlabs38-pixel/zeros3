# F14 state

- Audit: F14 Independent synthesis, architectural decisions and development queue
- State: **closed: LIMITED** (closed 2026-12-03T09:02Z); lease released
- Run token: d9e5125611dfbe85a8a3441c2c852f83
- Claimed: 2026-12-03T08:38:46Z
- Lease: released at close (last Lease-until 2026-12-03T09:39:43Z)
- Audit branch base: 6e24966 (DF26 close: DF26_EFFECTIVE), branch created by an earlier session
- Primary source pin: e8e86c5 (DF27 close; zeros3.go identical to DF27 qualified fcc250c)
- Development state at claim: research/next 57b83ea (DF28 active, provisional; not a stable baseline)
- Inputs at claim: F7 f25d853 COMPLETE, F8 f585174 COMPLETE, F9 17025b3 LIMITED, F10 81734b5 LIMITED, F11 1952fcd LIMITED, F12 81fcd65 LIMITED, F13 eb9b916 LIMITED (all closed on audit/df-f7-f14)
- Launch context: launched alone by the owner's coordinator after F13 closed. Coordinator assignment: F14 only, no successor claim.

## Next step
None for F14. No successor audit claimed (coordinator assignment). Development work is listed in DEVELOPMENT_QUEUE.md; nothing here changes development.

## Decisions made while the owner was away
- Primary pin `e8e86c5` (DF27 close), the newest closed batch; DF28 heads (`57b83ea`, `a8fc90b`, `8915546`) treated as provisional and checked with focused tests only.
- F9, F10 and F13 measurements were not rerun; their receipts are carried over and labelled as such. Rechecks were spent on the remote-tier findings, where a defect loses data.
- F14-001 rated CRITICAL, consistent with F8-001: reproduced deletion of the only copy of live data.
- Verdict LIMITED rather than COMPLETE because of the explicit exclusions in README.md (no full suite, no full -race, no real provider, no power loss, no remeasurement).
- At close, research/next had moved to `8915546`, which integrates the F14-001 change lines verbatim. Recorded and retested (raw/p1/*8915546*); status stays CONFIRMED at the pin.
- F7-F13 rechecked on the remote before close: all closed (F7, F8 COMPLETE; F9-F13 LIMITED).

## Progress (2026-12-03T08:43:04Z)
- Read F7-F13 READMEs and FINDINGS, DF27 report and ledger, DF28 ledger.
- Verified F8-001 and F7-002 audit patches are integrated verbatim at e8e86c5 (functions byte-identical to patched a477f50) and unchanged at 57b83ea.
- Rechecked F8-001 (fixed) and F8-002 (still loses data, docs only) on the real e8e86c5 binary.
- New: F14-001 CRITICAL published in CHECKPOINT_FINDINGS.md (collect with lost stub+sidecar).
- 2026-12-03T08:48:51Z: F14-001 patch + regression test published (patches/), real binary before/after, applies at 57b83ea.
- 2026-12-03T08:54:43Z: MASTER_FINDINGS.tsv (59 rows) drafted; patch apply matrix (raw/patch_apply_matrix.txt); gate rechecks at 57b83ea (raw/recheck/gates_57b83ea.txt); F10 tests at 57b83ea (raw/df28_f10tests.txt). Next: crosswalk, decisions, queue, patch index, README.
- 2026-12-03T09:02Z: crosswalk, decisions, queue, patch index, README, FINDINGS.tsv, METHOD, REPRODUCE; development's F14-001 integration at 8915546 retested (PASS). Closed LIMITED.
