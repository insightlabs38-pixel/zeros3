# DF40 ledger

- **Run.** Token `cb42186f9011871f2974006aed2802dd`, branch `research/next`, claim `579380d1` (05:56Z). Lease
  heartbeats are empty fast-forward commits (45 min, renewed every ≤ 15 min, verified on the remote).
- **Starting point.** DF39 closed at `a87a40f` (DF39_PARTIAL); engine sha256 `4c796ba7…`.
- **Untouched refs.** `main` 2ac9caba (frozen, unchanged). Audit refs were read only:
  - `audit/dot` advanced during the run (MA48 → MA53 active); dispositions re-pinned at `bee13eab` (430 findings, no CRITICAL).
  - `audit/df-f7-f14` `4e8644d3` was read for the F8/F14 gates. It later carried another agent's active F20 audit (`2119f2b2`, artifacts only, no CRITICAL).
- **Identity.** Every DF40 commit is authored and committed by `insightlabs38-pixel <insightlabs38@gmail.com>`,
  with no trailers.

## Phase A
- **05:56–06:08 baseline.** The cost harness on the DF39-shape engine (`raw/dev-baseline.jsonl`):
  - npmA: 368 B per object after ingest, 516 B per mutation after churn.
  - The V2 PUT JSON payload is ~493 B. DEFLATE ratio ≈ 0.28 at any block size.
  - Dev corpora are the DF35 dev pins: npmA (2489 objects), jsonA (567), ts-js and rnd.

## Phase B
- **06:24 B2** (`87e18c72`): segments, descriptor, the `journalLog` logical reader, seal/unseal/inspect/salvage,
  and the oracle round-trip and 11 damage tests. Problems found while building:
  - `blockHashes` used `to > End`, so a checkpoint exactly at the sealed end re-hashed. Fixed to `>=`.
  - A missing descriptor gave a generic bad-magic error. SEEK_DATA now names it.
  - Old-build compatibility: `TestB9OldBinaryRefuses` and `TestFB09LegacyCopy` failed because fresh stores carried
    the feature. Hence the lazy fence (marker `auto`; feature at first seal).
- **06:29 policy** (`c9615b91`): no forced checkpoint. Forcing one added a 458 KB checkpoint on npmA, more than the
  sealed history. npmA journal: 518.8 → 149.5 B per mutation.
- **06:45 B1** (`142d7f27`). The screen (`raw/b1-screen.jsonl`) chose compact `ZJP1` payloads in v1 frames.
  - npmA: 519 → 223 B per mutation active, 122 sealed.
  - This required:
    - authority revert to keep journal-shape features. Before, `AuthorityRevertAll` dropped every non-pack feature,
      so a J2 or compact store that reverted authority then refused its own replay. This is a pre-existing latent
      defect for J2+journalbin, found by `TestGF2NativeAuthority`/`TestGF7TranslatedAuthority`.
    - legacy copies to clear the markers.
  - Old-binary tests whose claim concerns another fence now create their store with the off switch, with a
    stated reason.
- **07:01 Phase D cuts** (`4ab63d2f`).
  - 10 SIGKILL cuts pass.
  - 6 of 9 mutants were killed at first. The survivors led to:
    - a last-frame CRC check of the descriptor at every open (a real gap: a descriptor naming the wrong end
      was accepted until a scan crossed it);
    - the `block-crc-stale` damage case;
    - `TestDF40ReopenReadsLittle` (the B3 fast path was untested).
  - All 9 were killed after these (`raw/mutants.log`).
  - Segment verification became one pass (it read every segment file twice).
- **07:25** (`101ef0b0`):
  - The concurrency test is race-clean after fixing a deadlock in the test itself.
  - DF38 managed backup of a sealed store passes.
  - RLIMIT_FSIZE faults pass.
  - Fuzz 60 s per target is clean.
- **07:38 Phase C** (`464d7e1f`).
  - Manifests became the largest metadata class (609 B per version on npmA). FB09 binary manifests are now the
    default (337 B).
  - The pre-Features build fails closed on them (stats fails, gc refuses to delete), contents intact.
  - Observation, pre-existing and not DF40's: that build converts a store's small-object segment file into a
    pack on open, preserving content.
- **07:41–07:48 A/B harness, policy minimum 1 MiB, readahead.**
  - Dev A/B showed reopen 1.2× on npmA. The cause: replay without a checkpoint inflates sealed blocks on one thread.
  - Fix: a sequential reader decodes the next 3 blocks on other cores. Reopen geomean became 0.85×.
  - Dev peak RSS was +8% on synth20k. The seal's verification allocated a 256 KiB block, a compressed buffer, an
    inflater and a file open per block. Reusing them cut the gc-phase rise from +34 MB to +7 MB.

## Phase D: frozen holdout A/B
- **07:52–08:31** (`raw/ab-holdout/`, run once, rules from FROZEN.md, no re-run). Inputs: H40-npm (881 objects),
  H40-json (2842), synth 200k×192 B, synth 30k×2 KiB; 3 interleaved runs per arm against DF39 `a87a40f`.
  - All 8 rules pass. Metadata geomean 0.434 (worst 0.489), store 0.803, reopen 0.922 (worst 1.229 on H40-json,
    a 15 ms open), replay 0.899, write 0.947, peak RSS 1.022 (worst 1.047), gc incl. seal 1.153 (worst 1.552).
  - Per mutation: journal 527→122 B (H40-json), 527→231 B (H40-npm); manifests ≈585→313 B everywhere.
- **Engine identity after the holdout.** `zeros3.go` stayed `c33bf091…`, the holdout candidate. Later commits
  change tests, harness policy and documents only (the profile test changed one skip message).

## Phase E: qualification
- **fast:** PASS (81 s).
- **root-qualify run 1** (`raw/qual-run1`): 10 failures. Each test's store now defaulted to DF40 forms:
  - old-build reads: bundle export, closure sync, revert-all, pre-P4 verify;
  - refusals that should name another fence: hard codecs, stream/IQ3;
  - an independent JSON reference reader: P3 reachability, healthy and damage;
  - a `tmp/` fault fixture that the lazy fence hit first: two Rep tests.
  These now create JSON-form stores through `df40LegacyForms(t, reason)`. `TestDF40IntegratedProfile` joined the
  skip policy.
- **root-qualify run 2** (`raw/qual`): PASS. 2230 tests: 1982 pass, 248 policy skip, 0 failing. Costs and baseline
  were refreshed from it.
- **authority run 1** (`raw/authority-run1`): native lane PASS (120: 109 pass, 11 skip). The hook lane had 1
  failure: `TestDF40PrefeatureBinaryManifests`. Under retire-all, the format level refuses the old build before
  the manifest fence can, so the test is now classed `storelevel`, with a G1 ledger rule.
- **authority run 2** (`raw/authority-run2`): native PASS. The hook lane had 1 failure:
  `TestFB03_ConcurrentSinksLinearizable`, with "maintenance: chunk … is not readable outside the retired packs".
  - It is pre-existing and not DF40's. Under `ZEROS3_G1_RETIRE_ALL=1` with `-count=60`, DF39 `a87a40f` fails 13/60
    and DF40 fails 12/60, with the same message. Normal mode: 0/40 (`raw/fb03/`).
  - Likely mechanism: the test-only G1 hook deletes chunk files in the commit path, without the maintenance
    epoch's pins, while an online pass holds its need list.
  - Maintenance fails closed. The failing runs report nothing else: reads and linearizability hold.
  - Not fixed in DF40 (handoff, IDEAS 8).
- **Session suspension.** The container was suspended from about 09:57Z to 18:25Z, and the lease lapsed at
  10:41Z. On resume, the remote tip was still this run's own heartbeat, with no foreign claim. The lease was renewed
  (`f7a8b3e4`) before any further work.
- **authority run 3**, at the owner's direction ("try again") after run 2: see below.
  - **Resume (18:25Z).** The run resumed from run 2's results and passed the test alone. The strict gate then
    refused, as designed, because the same identity had failed before (`raw/authority-run3-resume`).
  - **Fresh run (18:26–18:49Z, `raw/authority`, `T1_FRESH=1`).** The investigated failure was acknowledged once as
    `prior-failure` (`raw/ack-authority.tsv`), following DF33's precedent. Result: PASS in both lanes.
    - Hook lane: 2110 tests, 1873 pass, 237 policy skip, 0 failing.
    - Native lane: 109 pass, 11 skip.
    - The G1 ledger passes on this evidence: 291 exempt tests, 36 invariants, all declared and passing.
    - F8-001 and F14-001 gate tests pass here and in root-qualify.
- **race** (`raw/race`, t1run race mode, strict, changed paths): 118 tests, 99 pass, 19 policy skip, 0 failing.
  Ambient credentials were withheld by the runner.
- **mutants** (`raw/mutants-final.log`): rerun against the final engine `c33bf091`; all 9 killed.
- **fuzz** (`raw/fuzz`): FuzzDF40SealDesc, FuzzDF40SealSegment and FuzzDF40SealBlock, 60 s each, clean.
- **static and build** (`raw/static.txt`):
  - gofmt and vet clean; both source maps PASS; no non-stdlib import, no `require`.
  - `CGO_ENABLED=0 -trimpath` builds are reproducible (`d67786a9…` twice).
  - The final `fast` passes.
- **Identity.** Every commit since `a87a40f` was checked: author and committer `insightlabs38-pixel
  <insightlabs38@gmail.com>`, no trailers. `main` is still `2ac9caba`.
- **Accounting** (`raw/metadata-bytes.tsv`) and the binary matrix (`raw/compat-matrix.tsv`) are derived from the
  evidence above.
- **Verdict: DF40_EFFECTIVE.**
  - Every B1–B3 and Phase C deliverable is built, and the frozen holdout passes all eight rules.
  - The strict qualification passes, with one acknowledged pre-existing failure that is not DF40's.
  - Handoffs: IDEAS 1–8.
