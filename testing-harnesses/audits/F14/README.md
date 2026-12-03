# F14: independent synthesis, architectural decisions and development queue

**Verdict: LIMITED.** Synthesis of F7–F13 (all closed on `audit/df-f7-f14`) with independent rechecks of the remote-tier findings on the real binary. One new CRITICAL found, reproduced, patched and tested. Primary pin `e8e86c5` (DF27 close; engine identical to qualified `fcc250c`). DF28 (`57b83ea`, `a8fc90b`, `8915546`) is active and provisional; it was checked with focused tests only.

## Serious findings
- **F14-001 CRITICAL, CONFIRMED (new).** `remote collect` deletes the only remote body of a live pack when that pack's stub and `.remote` sidecar are both missing (file loss, partial restore, emptied cold directory). Real binary over signed HTTP at `e8e86c5`: one lost pack, 1 body deleted, 5/6 objects readable after restore; emptied directory, 6 deleted, 0/6 readable. Same root cause as F8-001: liveness comes from the cold directory listing, not the store's records. Patch `patches/F14-001_collect_requires_reachable_store.patch` (9 engine lines + test) makes collect refuse unless the reachability scan that local GC uses is OK. Development integrated identical change lines at `8915546` while F14 ran; the test and the real-binary scenario pass there (`raw/p1/*8915546*`). Still open at the pin; keep the gate through DF28's close.
- **F8-001 CRITICAL, ALREADY_FIXED** at DF27 (rechecked on the real binary: unreadable, damaged and sidecar-less stubs all refuse).
- **F8-002 HIGH, CONFIRMED open.** A filesystem copy of a remote-tier store loses objects once the original collects (k000, k001 unreadable after restore at `e8e86c5`). DF27 changed docs only. Needs an owner decision on retention or copy identity (D4).

12 MEDIUM and 44 LOW rows are deduplicated in `MASTER_FINDINGS.tsv`; 5 of the MEDIUMs are fixed (F7-002 at DF27; F10-001/002 and F12-001/004 provisionally in DF28).

## What to do next (`DEVELOPMENT_QUEUE.md`)
1. **Now:** keep F14-001's gate (N1); until it ships, no `remote collect -apply` on a store whose `verify` fails (N2); turn gofmt and race/tag lanes green (N3; gofmt and both tag-lane vet runs fail at `57b83ea`).
2. **DF28 close checks:** F10's floor test no longer reaches its 507 precondition (the gate trims instead); rewrite it, don't weaken it. Measure F14-002 (LOW: full plan-cache directory scan on admission near the floor).
3. **DF29** remote safety and qualification hygiene (F8-002, F8-006, F11 gates). **DF30** optimizer proportionality, then XD LZRC experiment. **DF31** prefix fetch, remote compaction, structure.
4. **Before release:** real provider, power loss, matched comparative baselines (F13-001).

## Decisions (`ARCHITECTURAL_DECISIONS.md`)
Retain content identity, feature fences, the single-file engine and the plan cache's integrity model. **Replace** directory-listing liveness for remote deletion with store reachability plus stub/sidecar agreement (D3). Refine cache budgets, cost model, optimizer slices and qualification. Experiment with LZRC in XD frames and prefix fetch. Owner decisions: backup semantics for remote-tier stores (D4), real-world qualification (D16).

## Disagreements with earlier records
- "F8-001 fixed" (DF27) is true for the reproduced cases but the invariant was not restored; F14-001 is the remaining hole.
- DF28's plan-cache trim makes F10's 507 test vacuous rather than failing honestly.

## Scope and limits
Did not rerun F9, F10 or F13 measurements (carried over with their receipts). Full root suite, full `-race`, real cloud providers, power loss and media faults NOT RUN. Audits do not qualify development. Details: `CROSSWALK.md` (revisions, root-cause clusters RC-A..RC-I, incomplete scope), `PATCH_INDEX.md` (every audit patch against three heads), `METHOD.md`, `REPRODUCE.md`, `STATE.md`.
