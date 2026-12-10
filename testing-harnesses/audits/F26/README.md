# F26: qualification architecture

Verdict: **COMPLETE.** C1+ change-aware root selection kept every detection on a frozen holdout (0 misses, 6
detected of 12) at 27.5% of the incumbent's test CPU, 5.6-6x faster wall on off-core edits; authority and race
savings are modeled, and real DF closes still select everything.
Engine pin DF63 close ed7845db (root-qualified). DF64 3089901d closed 7 min after the claim and is now both the
latest closed and the latest fully qualified engine (STATE.md). Host: 4 vCPU Xeon @2.30GHz, 15 GiB, no PMU.
Rules were pre-registered before any holdout existed (raw/prereg.json, 6 amendments, each with its commit).

## Where qualification time goes (raw/costmap.tsv, DF64 Q2)
- authority-race 9421 s wall, **81.2%** of the qualification wall; authority 10.4%; root 4.7%; race native 3.7%.
- Two crash matrices (B10SpliceCrashMatrix, B8CrashMatrix) are 19.2% of authority-race test seconds.
- The root lane is the cheap part: A/A at the pin 500-629 s wall, 1939-2087 process CPU-s, 2394 tests, 0 failures.

## What was built (code/, patches/)
- `f26q impact` (C1): declaration-level change selection from per-process-group `-cover` maps plus static
  widening; fails closed on init, initializers, non-Go inputs, new or unmapped tests, failed cover runs and 63
  opaque tests. C1+ adds `-invariant` and `-label-literals` (off by default) to drop the producer-identity pair
  that the regeneration step rewrites on every edit, while still selecting every test that names it.
- `f26q plan|receipt|aggregate`: plan-bound shard receipts. `code/triage.sh` + raw/flakes/registry.tsv.
- `t1run` v6 (patches/t1run-f26.patch): `-cover`, GORACE and scratch filesystem in the cache identity, 3 tests.
  Engine test patch (patches/engine-tests-f26.patch): 19 test files, no production file. Both apply at the pin.
- Evaluation: code/eval-mutant.sh (disposable copy with history, regenerate, select, run selection, run the
  complement), code/detect-report.py, code/race-relevance.py, code/receipts.py (raw/receipts.tsv).
- Runner and selector tests pass: t1run `go test` ok, f26q `go test` ok (incl. TestImpactInvariantPair).

## Detection (incumbent = full root lane; a selector miss = complement fails, selection passes)
| Set (selector, frozen before the set existed) | Mutants | Both detect | Selector miss | Neither | Selection test CPU |
|---|---|---|---|---|---|
| Holdout 1 (C1, seed 2612) | 12 | 6 | **0** | 6 | 58.2% of incumbent |
| Holdout 2 (C1+, seed 2612 skip 24) | 12 | 6 | **0** | 6 | 27.5% of incumbent |
| Dev reruns (C1) | 4 | 3 | 0 | 1 (M5) | ~57% (M4, M5) |

- Both claim rules are met: no holdout mutant that the full root lane detects escapes the selection (prereg
  amendment 6 for C1+). With 6 detected mutants per set, the 95% upper bound on the miss rate is still 39%.
- False positives: null mutant (no change) in a disposable copy 0/2393 (raw/null); A/A aa1, aa2 0/2394.
  Dev M5's only complement failure is the registry heap fault on P3 (0/20 alone), not the mutant.
- Cost per suite and mutant: raw/holdout/detection.tsv, raw/holdout2/detection.tsv; per-run receipts with
  evidence sha256, source, binary and selection digests: raw/receipts.tsv.

## Speedups, measured vs modeled
- **Root lane, measured.** C1: 1.7x test CPU, 325-380 s wall vs 500 s. C1+ on holdout 2: 3.6x test CPU over all
  12 mutants; on the 7 off-core mutants 182-202 test CPU-s vs 1939 (~10x) and 84-90 s wall vs 500 s (5.6-6x).
  Core edits (G01 deep verify, G06 pack writer) select 94-95% and save nothing. Per change add ~35 s to
  regenerate the producer table (a commit pays it anyway) and ~14 s to select; per qualified base one cover run
  (728 s wall, 2791 CPU-s).
- **Plain C1 vs C1+ on the same holdout-2 heads** (raw/holdout2/c1-vs-c1plus.tsv): mean selected test seconds
  54.1% vs 28.1%; the identity-pair floor was the whole difference.
- **Authority and race lanes, modeled only.** C1+ selections hold 10-11% of authority test seconds and 5-7% of
  authority-race test seconds on the off-core mutants (9x and 15-19x). Selection was not validated inside the
  hook lanes (pre-registered as too costly), and DF closes select everything, so the 5-10x authority target is
  met only on a model of between-close runs. Sharded receipts: 3-host root wall ~240 s vs 540 s (modeled).
- **Race relevance, measured probe, modeled saving** (raw/race-relevance.txt): 592 of 2026 race-lane tests never
  start a goroutine of their own, but they hold only 3.5% of authority-race test seconds. Dropping them from the race
  build saves ~2.9% of qualification wall: the race lane's cost is in genuinely concurrent tests.

## Findings for the engine and its harness
- **Real engine commits select everything.** DF61 and DF63 change shared test helpers (2301 and 2390 tests with
  changed test code, raw/hist). C1 and C1+ save nothing on a DF close; they pay off between closes.
- FB03_ConcurrentSinksLinearizable fails 19/60 in the hook lane at the pin, 0/20 without the hook, 6/20 at DF64.
  Cause: the G1 seam hides retired chunks from reads while their pack records stay indexed, and retires outside
  maintenance passes. A seam artifact, but the hook lane cannot certify maintenance changes while it fails.
- Flake triage (raw/flakes): P3 heap fault 0/20 alone, seen only in full runs; B4InFlightPutAcrossPass 0/10 plain
  and 0/10 with shadow counters; TestAuthorityPersistenceLossModel fails 10/10 with scratch on tmpfs and 0/10 on
  ext4, a deterministic filesystem dependence of its strace replay check. tmpfs scratch is rejected (no gain).
- 12 of 24 holdout mutants survive the whole root suite (raw/holdout*/MANIFEST.tsv): error paths never taken
  (runAuthority similarity open, lz4 replay, TC reader Skip, DX decode), boundary flips and a deleted
  packWriter.close sync wait. Not checked for equivalence; the sync wait is a race-lane candidate.
- Disposable evaluation copies need the engine's git history: without it a history-dependent test skips and the
  strict gate counts the skip as a detection (amendment 5). A null mutant (no change) runs the full root suite in
  such a copy with 0 failures (raw/null).

## Limits and what is left
- Amendment 5 (history in the copy) came after H01 was seen; the holdout was rerun from H01 and v1 kept.
  Dev M3 ran under the amendment-2 selector and was cut by hand (4 fail, 8 timeout before the cut).
- C1+ was designed after holdout 1 was seen; only holdout 2 is its validation, and it holds 6 detected mutants.
- Mutants are single-site edits in executed code; DF61 and DF63 replays show real closes select everything.
- The pin is DF63; DF64 closed after the claim and is the latest fully qualified engine. Not rerun at DF64.
- aa1 overlapped niced builds; A/A wall spread is 500-629 s, so wall gains under ~20% are not claimed.
- Left for a DF: a faithful G1 seam (FB03), narrowing "test code changed" to called helpers, sampled crash
  matrices, incremental reachability in the hook, persisting the cover map per qualified commit.
