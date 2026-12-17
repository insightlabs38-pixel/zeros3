# DF43 ledger

## Claim
- Run token: cf019ecae60e46fae46c21efce816e72
- Claimed 2026-12-06T02:55:39Z, lease until 2026-12-06T03:40:39Z
- Source: research/next cc44a306 (DF42 close, DF42_PARTIAL); main 2ac9caba (frozen, untouched)

## Reconciliation (03:00Z)
- DF42 closed DF42_PARTIAL at cc44a306 (engine 018bfc88). DF39 I1/I2 (optimizer index memory) and DF38 E5 /
  DF39 I6 (protected-set merge) were still open in DF40-DF42 IDEAS; neither was addressed by DF40-DF42.
- Audits read only: audit/dot 85e392cf (LR64 active; 821 findings, 1 HIGH patch-ready MA17-001, no CRITICAL; held),
  audit/df-f7-f14 b965e7f6 (F21 closed). No Dot patch applied.

## Phase A (DF42 engine, TestDF39IntegratedProfile seed 1; raw/phaseA)
- Optimize 6.4 s of 8.5 s wall; peak RSS 730-790 MiB for 127 MB logical; peak live heap 350 MB at end of optimize.
- CPU: index insertion 55% (dwDcoreIndex.indexBase cum). Allocation: index tables 3.5 GB of 6.0 GB.
- Index cache trace: 380 gets, 250 builds of 104 distinct bases (16 MiB tables, cache held ~2): target-major
  planning rebuilds a family's bases for each target. Belady at 2 entries still 267 misses (no cache fix).
- Live heap owners at peak: decoded sources (authWinCache, 160 MiB cap) ~140 MB, index cache 48, chunk cache 32.

## Development (dev seeds 1, 2, 7 only; raw/dev, VARIANTS.txt)
- Constant-only screens: source cap 160 -> 32 MiB cuts RSS 23% at +4% optimize time; index cache 48 -> 24 MiB
  helps neither. So memory is mostly the source budget, and time is the rebuild pattern.
- C1 base-major trials: optimize 0.80x, identical outcome, RSS +12% (4 concurrent private tables). C2 added
  recycled tables and locality-0 estimates (0.75x). C3 added the proportional source budget (RSS 0.80-0.90x).
  C5 limited prediction to rankings <= Candidates: a warm-cache test found 9 mispredicted programs on an 8-version
  family; after the change, every program matched ahead is taken. C6 added 64 MiB table admission and a
  per-base cancellation check.
- Plan revisions: no replacement policy (Belady still 267/380). Slot-width compaction was left to Dot's held
  LR38 research. The maintenance mark was measured, not changed (IDEAS D43-I5/I6).
- Protected-set merge: decode to entries + sort was 2.2 s / 725 MiB at 3x10^6; runs + heap merge 0.43 s / 229 MiB.

## Confirmation
- Freeze `5bdec2d4` (03:33Z) before any h43 input ran. Candidate `a47959a2`, engine `bbe36af7`. h43 03:33-03:41Z,
  nothing else running. R1-R8 PASS (`raw/h43-rules.txt`).
- After holdout (labeled), engine changes: atomic test counters (`preJobs`, `authIdxCache.gets`), and the
  defect fix below. Neither runs on a successful pass beyond an atomic add (`raw/engine-diff-after-holdout.diff`
  is the counters diff).

## Defect found by qualification (fixed)
- Root-qualify run 1 (`raw/qual-run1`, binary 668055823b1e): 2251 selected, 2002 pass, 248 skip,
  1 fail `TestDF32ParallelCancel`: exit 2, panic in `warmVerify` merge (`df32-cancel-panic-repro.txt`, 4/6 stressed
  processes). A base worker that returned early (cancellation; also any early return before its trial slice
  existed) left `tri[i]` nil, and the merge indexed it. This was a DF43 defect, not pre-existing. Fix: skip such
  bases (their targets match their own trials).
- Regression `TestDF43BaseMajorUnreadableBase`: cancels at every successive Err check of a pass. With the guard
  mutated away it FAILs (M6). Stress: 90 + 90 runs of the DF32 test and the regression, 6 concurrent processes,
  0 failures.

## Mutants (raw/mutants/mutants.txt): 6/6 killed
M1 no table clear, M2 no dedup, M3 wrong locality, M4 trials not used (killed once the test asserted index-free
jobs; it survived the first version), M5 no admission, M6 no nil guard.

## Qualification (final engine 5f0c4694, test binary 083fc8a5)
- fast PASS (raw/fast/fast-final.log). Root-qualify run 2 (raw/qual-run2) PASS on the previous test binary.
- Authority run 1 (raw/authority-run1): 3 fail. TestDF43BaseMajorUnreadableBase failed because under the hook its
  chunk was already retired, so its removal step could not run, and the removal never reached warmVerify anyway.
  The test became TestDF43BaseMajorCanceled (cancellation sweep only; M6 still killed). FB03 is a known flake;
  FB10 is a known load-sensitive test (raw/flakes, engine-independent).
- Root-qualify run 3 (raw/qual) failed only on the rename (REMOVED vs baseline). It was resumed with the `removed`
  ack (raw/ack-qual.tsv): PASS 2252 = 2004 + 248.
- Authority (raw/authority): FB03 failed in attempt 1 (authority-attempt1.tsv); the resume reran it, it passed,
  and the `prior-failure` ack (raw/ack-authority.tsv) applies. PASS 1895 + 237; native 109 + 11; g1_ledger exit 0.
- Race (raw/race): 52 selected, 47 pass, 5 skip. Static (raw/static.txt). After the static check, the lab file
  got build tag df43lab so the harness module vets (h43.sh and REPRODUCE build it with -tags df43lab).

## Close
- Verdict DF43_PARTIAL. Adopted: D43-I1/I2/I3, confirmed by h43 R1-R8. Unresolved: maintenance pass
  proportionality (I5/I6, measured only), long-ranking trials (I4), encode-phase reuse (I7).
- Audits at close: audit/dot 042eca27 (LR70 active, no CRITICAL; held), audit/df-f7-f14 b965e7f6. main untouched.
