# DF39 method

## A. Authority qualification
1. **Baseline.** The full authority mode (`ZEROS3_G1_RETIRE_ALL=1`) ran on the DF38 engine before any change
   (`raw/a/authority_baseline_df38.tsv`, `raw/a/t1-authority-baseline-df38.json.gz`): 2089 selected, 1691 pass,
   220 policy skips, 178 failures. The baseline test binary was checked not to contain any DF39 test.
2. **Hook semantics.** The G1 hook stands in for a gc that runs right after each commit. Before DF39 it retired
   every chunk of the committed manifest. It now retires only the candidates that production reachability
   (`computeReachability`, every live root) no longer references, and only for a body whose closure is held
   (as production reclaim requires). An independent oracle (`g1OracleNeeded`, from `eachLiveManifest`,
   `authClosureOrder` and `authRecordChunks`) checks a 40-step random sequence over 3 seeds: put, delete, copy,
   multipart, snapshot, version restore, optimize and revert-all. After every step, no needed chunk may be
   retired, every read must be exact, and deep verify must pass at the end. The mutation seam `g1NoReach`
   (retire everything again) is killed by both the oracle and the CDC-authoritative-version regression
   (`raw/mutants/mutant_g1_noreach_oracle.txt`).
3. **Residual triage.** Each remaining failure was rerun in its own process (a nil-deref in one test had
   aborted serial runs). It was then read down to its first wrong assertion and assigned to one of:
   - an engine defect (fixed with a regression test);
   - a fixture defect (fixed to use the production reader);
   - a mode-specific assertion (made conditional on the hook, with exactness still asserted);
   - a CDC-specific premise: `g1CDCSpecific(t, class)` with a per-test reason, so the test runs with CDC
     authoritative and its invariant must be declared by a passing test on retired content
     (`testing-harnesses/z4/c1/g1_ledger.py`).

   There are no blanket skips. The exemption is per test function and its reason is in the source line.
4. **Lanes and receipts.** `scripts/validate.sh authority` runs the retire-everything lane and the native
   authority suite, both under `-strict` (exact skip policy), and writes separate evidence (`authority.json/.tsv`,
   `authority-native.json/.tsv`). `g1_ledger.py --evidence` is applied to both evidence files.

## B. Defect cuts
- **P1B claim leak.** A crash-shaped panic at `publication-prepared`, while the overlapped loose flush is held at
  `cas-before-rename`, reproduced the DF38 symptom: the request unwound while its deferred publication still held
  claims (`raw/a/p1b_join_regression.txt`, fails before the fix and passes after).
- **FB08.** The time budget is now a pure function (`nativeWireWorth`) with a probe seam (`nativeWireProbe`), so
  the budget is tested deterministically. Mutant M2 (budget ignored) is killed (`raw/mutants/mutant_fb08_m2.txt`).
- **df15framing** is the record of DF15's rejected rule. Its patch applies only at `1caddef`
  (`git apply --check` fails at HEAD), so it is marked as a research record, not a maintained lane.

## C. Integrated efficiency
`TestDF39IntegratedProfile` (lab lane, `ZEROS3_DF39_PROFILE`) drives the public engine API end to end; the CPU
profile comes from `-test.cpuprofile`. Development used seeds 1 and 2. Changes had to keep the optimizer's outcome
byte-identical (digest over every record's form, bases and pieces). Rules and holdout were committed (`FROZEN.md`,
`b340552f`) before the holdout was run once, interleaved A/B, with nothing else running (`code/holdout.sh`,
`code/holdout_rules.py`).

## D/E. Audit and qualification
Dot (`audit/dot`) and Duet (`audit/df-f7-f14`) were read only. `AUDIT_DISPOSITIONS.tsv` is generated from Dot's
`FINDINGS.tsv` at a pinned commit (`code/dispositions.py`). Qualification commands are listed in `REPRODUCE.md`;
no benchmark ran during a qualification run.
