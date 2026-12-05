# DF39 ledger

- **Run.** Token `ec3c2a1c745c2563e695cdfc8a196705`, branch `research/next`, claim `4eef381b` (00:43Z).
- **Starting point.** DF38 closed at `7a97e801`; engine from DF38 `34b92e7c`.
- **Untouched refs.** `main` 2ac9caba (frozen, unchanged). Audit refs were read only:
  - `audit/dot` advanced during the run, MA36 → MA40 active; dispositions pinned at `603c6b42`.
  - `audit/df-f7-f14` read for the F8/F14 gates.
- **Identity.** Every DF39 commit is authored and committed by `insightlabs38-pixel <insightlabs38@gmail.com>`.

## A. Authority qualification
- **00:44Z baseline.** DF38 binary in authority mode: 2089 selected, 1691 pass, 220 skip, 178 fail (DF34 had 151).
  - Receipts: `raw/a/authority_baseline_df38.tsv` and its evidence.
  - The failure count was inflated by two harness defects, not by the engine.
- **Defect H1: G1 hook.** The hook retired every chunk of each committed manifest. That included chunks still needed by
  CDC-authoritative versions (a materialized or reverted record), by other live roots, and by bodies whose closure
  is not held.
  - Fix: retire only candidates absent from production reachability, and only for a servable body.
  - Regressions: `TestDF39_G1HookKeepsChunksOfCDCAuthoritativeVersions` and the oracle sequence (3 seeds × 40 ops).
    The `g1NoReach` mutant fails both.
- **Defect H2: t1run.** The parser took a child process's quoted `--- FAIL` (indented, no subtest slash) for a
  result of its own. A batch then failed whole with "tests outside the selection ran: TestAuthHelperProcess"; this
  caused 46 of the apparent failures.
  - Fix: `parse` ignores indented non-subtest result lines; `runnerVersion` is now `t1run-v4`.
  - Regression: `TestQuotedChildResultIsNotAResult`; its mutant fails.
- **Fixture fixes.** DF22, DF23, DF31 and DF35 read through `newStreamReader` or `casRead` instead of the
  production reader; they now use `openServedReader` or `openObjectReader`. DF22 and DF38 fixtures pack live body
  pieces before tiering under the hook. F14 and DF38 stub tests now pick a stub whose pack holds live data.
- **Residual after H1/H2 and fixtures:** 124 tests (`raw/a/residual124_after_hook_fix.txt`).
- **Engine defect E1, found in the residual (TestB4DeadDigestReusedDuringPass/maint-swapped).** The sequence:
  1. A PUT reuses content whose body record is orphaned (its object deleted).
  2. The PUT lands after the online pass swapped away the packs that held the record's pieces.
  3. `mpinManifest` pins the record, so it is revived, but its pieces and its base (not pinned, because the walk stops
     at the first missing piece) are gone.
  4. Reads fall back to CDC, so no data is lost. Deep verify, however, reports permanent "missing authority" damage
     that no later pass clears.

  Reproduced without the hook on the production path.
  - Fix: `maintDropBrokenRevived` rechecks every revived body to a fixpoint and removes those whose closure is not
    held. New report field `broken_revived`.
  - Regression: `TestDF39OrphanBodyReusedDuringPass`; reconciled and condemned keep and serve the record, swapped
    removes it. Two mutants killed: the call removed (counter check), and a faked counter (record and verify checks).
- **Engine defect E2 (diagnostics).** When a body could not be read (e.g. no remote credentials) and its CDC chunks
  were reclaimed, the error named only the missing chunk file. The fallback reader now wraps it with the body's
  error (same error class). This is what made DF22 credentials pass under retirement.
- **Classification of the remaining 120 tests.** Each test carries `g1CDCSpecific(t, class) // DF39: reason`, by family:
  - `cdcbaseline` (new class): 22 optimizer, admission and grouping tests whose premise is a fresh CDC store.
  - `hook`: 17 fixtures that publish their own records over the hook's, or count publication boundaries
    (18 with DF27 churn, below).
  - `cdcref`: 16 fixtures naming CDC chunk ids in records or representations, or modelling manifest chunk counts.
  - `layout`: 40, `corruption`: 11, `storelevel`: 4, `accounting`: 10.

  FB10, DF22 and DF35 were not exempted: they now assert exactness under retirement. New ledger rules cover every family; the
  pre-existing unexplained K7 exemption has a rule now. New invariants with declaring tests that pass on retired
  content or natively:
  - `admission-from-cdc-exact` (TestAuthorityDeltaLifecycleAndReclaim)
  - `optimizer-exact-on-retired-content` (DF39 oracle; asserts the optimizer ran)
  - `copy-exact-on-retired-content` (FB10)
  - `remote-collect-protects-live` (TestDF38CollectLostUnprotectedStub)

  All 124 then pass in isolated processes, with GF3's corpus panel a policy skip
  (`raw/a/residual_after_classification.txt`).
- **Not done: `storeRepSource` virtual fallback.** Representation fixtures build reps from CDC chunk ids. Production
  representation producers do not name another object's CDC chunks, so this is recorded as IDEAS I3, not as a defect.
- **Authority run 1 (02:18–02:37Z, `raw/authority-run1/`).**
  - Lane 1: 2096 selected, 1859 pass, 236 policy skip, 1 fail. Native lane: 120 selected, 109 pass, 11 skip.
    109 of the native results were reused under full identity from root-qualify.
  - The failure was TestDF27OnlineOptimizeChurn. It passed 6/6 in isolation. Under 4-way load it failed 3/12 in the
    hook lane and 0/12 in the normal lane (`raw/df27/`).
  - Signatures: "authority: stale generation" and "no base record is shallow enough". The hook publishes a body
    record at every commit, racing the serving optimizer's transitions of the same content. The generation check
    correctly refuses the optimizer's write, which counts as a slice failure, and the transition is redone at
    restart. Production has no commit-time publisher.
  - Classified `hook` (now 18 tests) with a ledger rule. The test binary changed, so root-qualify and the
    authority stage were both rerun. Run-1 receipts are kept, not overwritten.
- **Authority run 2 (02:51–03:09Z, `raw/authority/`).** PASS.
  - Lane 1: 2096 selected, 1860 pass, 236 policy skip, 0 failing. Native lane: 120 selected, 109 pass, 11 skip.
  - `g1_ledger.py --evidence` on both files: PASS. 290 exempt tests, 36 invariants, each declared by a passing
    test (`raw/authority/g1_ledger.txt`).

## B. Defect cuts
- **P1B claim leak (DF38 IDEAS).** Confirmed: an early failure or idempotent hit in `publish()` could unwind while the
  overlapped loose flush still held publication claims. `publish()` now joins it on every exit, panics included.
  Regression `TestDF39_PublishJoinsOverlappedFlushOnCrash` fails 3/3 before and passes after
  (`raw/a/p1b_join_regression.txt`).
- **FB08.** The time term is now testable (`nativeWireWorth`, `nativeWireProbe`). One preempted probe can no longer
  turn a compressible record raw: when only the time term refuses, the chooser probes once more and keeps the
  faster sample. Mutant M2 is killed.
- **df15framing.** A research record (patch applies only at `1caddef`), not a maintained lane; its header says so.
- **Optional DF38 subprocess and ENOSPC cuts:** not done (IDEAS I6).

## C. Integrated efficiency (FROZEN.md; holdout applied once)
- **Profile (dev seed 1).** The optimizer was 80% of the integrated wall time.
  - `dwDcoreIndex.insert` alone was 57% of CPU: random probes into tables up to 2^22 words.
  - The planning index cache (48 MiB) held about two 3 MB bases: 300 gets, 186 builds.
  - `encodeBlob` rebuilt single-base indexes planning had already built.
- **Changes.**
  1. Batched anchor insertion: hash a batch, touch its slots, insert in position order. The table is identical;
     `TestDF39BatchedIndexEqualsSerial` covers 7 cases, and the reversed-order mutant fails it. Micro: 0.45–0.70x
     build time.
  2. `encodeBlob` reuses the planning cache for single-base indexes.
- **Not adopted.** A larger cache: 192 MiB gave 0.84x optimize time at +25% RSS; 512 MiB was slower.
- **Holdout (seeds 101–103 at scale 1, 104 at scale 2; 3 interleaved repetitions):**
  - optimize 0.832x geomean (worst 0.855x);
  - integrated wall 0.866x (worst 0.881x);
  - outcomes byte-identical; other phases 0.993x.
  - R1–R4 and R6 PASS. **R5 memory FAIL:** peak RSS up to 1.147x, because the cache now stays alive through encoding.
  - Receipts: `raw/holdout/`, `raw/holdout-rules.txt`.

## D. Audits
- **Dot.** Still active (MA40), with no CRITICAL among 302 findings (1 HIGH, 13 MEDIUM). All are
  `HELD_BY_OWNER_DIRECTION` (`AUDIT_DISPOSITIONS.tsv`, `../DOT_BACKLOG.md`).
- **Duet gates.** F8-001 and F14-001 hold: their tests pass in root-qualify and in the authority lane.

## E. Qualification
- **fast:** PASS, 110 s (`raw/fast/`).
- **root-qualify:** PASS twice with the same numbers: 2216 selected, 1969 pass, 247 policy skip, 0 failing.
  - Run 1 (`raw/qual-run1/`) was on the binary before the DF27 classification; run 2 (`raw/qual/`) was on the final
    test binary.
  - Evidence JSON is stored gzip-compressed.
  - `costs-normal.json`, `costs-normal.meta.json` and `baseline-normal.tsv` were refreshed from run 2.
- **Static checks** (`raw/static.txt`): gofmt clean, vet OK, both source maps PASS, no non-stdlib import and no
  `require`, CGO_ENABLED=0 -trimpath builds reproducible (`5ebc6c26…`), static g1 ledger PASS.
- **Race (t1run race mode, changed paths):** 126 selected, 112 pass, 14 policy skip, 0 failing (`raw/race/`). Ambient
  credentials were withheld from the tests by the runner.
- **Fuzz** (decoders unchanged; hygiene): FuzzXDeltaEnvelope and FuzzAuthRecord, 45 s each, PASS (`raw/fuzz/`).
- **Mutants:** all killed (`raw/mutants/`):
  - M-B4 (two forms)
  - M-IDX
  - G1 `g1NoReach`
  - FB08 M2
  - t1run parser
- **Close:** DF39_PARTIAL.
  - Authority qualification green; no known authority correctness defect.
  - Phase C frozen rule R5 (memory) failed on the holdout, and the evaluated candidate is kept as measured.
  - Optional DF38 cuts not done.
  - No successor launched.
