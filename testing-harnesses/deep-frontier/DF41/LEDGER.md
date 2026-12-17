# DF41 ledger

- **Run.** Token `782587fa69773e7aa94706b0c14ae2d0`; branch `research/next`; claim `7635c154` (19:15Z), lease 45 min,
  heartbeats as empty fast-forward commits. Identity insightlabs38-pixel <insightlabs38@gmail.com>, no trailers.
- **Start.** DF40 closed `71441eeb` (DF40_EFFECTIVE, engine sha256 `c33bf091...`). Preparation before the claim
  (read-only, scratch worktree at `2e531f09`, whose `zeros3.go` is byte-identical to `71441eeb`) ran while DF40
  held the lease; no research/next edits until the claim.
- **Untouched refs.** `main` 2ac9caba; audit refs read only: `audit/dot` e3d8a776 (MA54 active: hold stands; no
  CRITICAL; MA18-004 LOW on `optSched.take` overlaps the scheduler region and stays deferred),
  `audit/df-f7-f14` 5c27a1be (F20 active; F19 at 4e8644d read for the trace harness).
- **Inputs.** F19 dev/holdout re-fetched with F19's `fetch_f19.py`; manifests byte-identical to F19's
  (`raw/manifest-f19-*.tsv`). These are development data here.

## Phase A (reproduce, attribute)
- F19 epoch analog on the current engine: esb-elf plans 9.22 MB vs 5.92 MB from CDC (+56%); whole dev +8.3% (41.47
  vs 38.29 MB) — all of it esb-elf. ng-mjs and pdfw-js (F19 holdout lock-ins at DF32) no longer lock in (DF33/34
  root candidates): the incumbent plans <= from-CDC. Holdout whole store: no gap.
- Attribution (`raw/phaseA/family-diag-f19lanes.txt`): the oracle, the incumbent search and a search from a virtual
  all-CDC start agree in every partition; the esb-elf root is pinned by `extDep` = a pruned version's record not yet
  collected. After `gc -apply` the same planner reaches 5.92 MB; whole dev reaches 38.17 MB, below from-CDC.
- Native DF27 runner (`code/zeros3_df41lane_test.go`): keep-last in the pass does not lock esb-elf in;
  API prune before the slice does, and nothing re-plans after collection (base ends 9.22 MB modeled).

## Phase B (mechanism; DESIGN.md)
- Released start + scheduler release + prune notes. Native esb trace lane: 9.22 -> 5.69 MB modeled, alloc 11.04 ->
  7.70 MB, +1 slice (+4.9 CPU-s on 42.6); reads exact, verify OK.
- Whole-store A/B (dev/holdout x trace/native): modeled bytes identical, drained allocation within 0.1%, background
  CPU +0..4% (`raw/phaseA/ab1-*`, `ab2-*`). Raw allocation differences were plan-cache size (D41-I8).
- Tests `zeros3_df41_test.go`: 9 mutants, all killed (restore omitted, released plan published, gap without
  transition/read cost, stale release, missing release hook, missing prune note, missing outside tracking).

## Phase C (destination, work avoidance)
- Cold economics (`raw/phaseC/`): cold/hot delta saving 0.78-0.80; 3 of 52 decisions flip, 8.6 KB total (D41-I3).
- Work map: holdout 37.6% of plan CPU on zero-saving families; a sketch gate on DF34 root candidates saves 4.9-7.8%
  on random controls only, not adopted (D41-I5, I6).

## Freeze and confirmation
- FROZEN pushed in `1f8fe6bb` (candidate engine `324cd17f...`) before the h41 fetch. h41 fetched after that push:
  1655 objects, 367 MB, no version skipped; trace 1686 ops (20 prunes). `scripts/validate.sh fast` then failed on
  the source map (43 line numbers shifted by the insertions) and gofmt of two research copies. The fix touches
  comments only: candidate engine `7b75af0f...`, identical code. The A/B runs this final identity; no rule changed.

## Qualification
- root-qualify run 1 (`raw/qual-run1/`, engine 7b75af0f): 2233 selected, 1984 pass, 248 policy skip, **1 fail**:
  `TestFB01SharedOpenDuringWrites` ("compact PUT lacks its required format markers"). Pre-existing DF40 defect:
  DF40's engine fails it 15/200 under load, 0/40 alone; the candidate 1/40 alone. A read-only open loads FORMAT.json,
  the live owner raises the compact feature durably and writes its first compact frame, and the reader then meets
  that frame. Fixed here (directly affects this batch's mandatory gate; no Dot overlap found):
  `refreshSharedFormat` re-reads FORMAT.json once for a read-only open (same store ID, supported by this build, never
  for an owner); `hookOpenAfterFormat` makes `TestDF41SharedOpenAfterFormatRaise` deterministic (fails without the fix
  with DF40's exact error). Fixed engine: 0/200 alone.
- root-qualify run 2 (`raw/qual-run2/`, engine 7b464621, test binary 1d4a5078): PASS, 2234: 1986 pass, 248 skip.
- authority run 1 (`raw/authority-run1/`): native lane PASS (120: 109 pass, 11 skip). Hook lane 3 failures:
  - `TestDF41ReleaseAfterCollection`: asserts the CDC-then-delta forms of a fresh store. The hook already published
    a record per object, so the premise differs. Classed `cdcbaseline` (DF39's class) with a G1 ledger rule
    (admission-from-cdc-exact, optimizer-exact-on-retired-content). Its invariants hold natively.
  - `TestB4InFlightPutAcrossPass`, pre-existing hook artifact: under the hook with 2 CPU hogs, DF40 fails 10/150 and
    DF41 12/150; normal mode with the same load 0/150 (`raw/flakes/`). The G1 hook does record work inside
    `PutObject` after the operation left the gate, so the test's `putDone` lags.
  - `TestFB03_ConcurrentSinksLinearizable`: DF40's known pre-existing hook flake (DF40 LEDGER, 12/60).
  The classification changes the test binary, so both lanes rerun on the new identity.
- authority run 2 (`raw/authority/`, final identity): native PASS. Hook lane: one failure, DF40's known
  `TestFB03_ConcurrentSinksLinearizable`. Reproduced on both engines under the hook (DF40 14/40, DF41 10/40) and
  acknowledged once as `prior-failure`. The resumed stage then passed both lanes. G1 ledger PASS.
- root-qualify run 3 (`raw/qual/`, final identity): PASS 2234 (1986 pass, 248 skip). Costs and baseline refreshed.
- Race subset PASS (`raw/race/`). Static: build, reproducible build and identity check OK.

## Disposition
- Verdict DF41_PARTIAL. Adopted: D41-I1 (released start + collection-aware re-plan). Its escape is confirmed on the
  fresh holdout (sass-js), but frozen R2 failed on esw-wasm bytes (D41-I9). Negatives: D41-I2 (multi-start),
  D41-I3 (cold pricing), D41-I5 (sketch gate). Open: I4, I6-I10.
- Extra fix: the DF40 shared-open format race (README).
- Dot hold respected; no audit patch applied. No main, audit or routine change. Successor not launched.
