# DF40 ledger

- **Run.** Token `cb42186f9011871f2974006aed2802dd`, branch `research/next`, claim `579380d1` (05:56Z). Lease
  heartbeats are empty fast-forward commits (45 min, renewed every ≤ 15 min, verified on the remote).
- **Starting point.** DF39 closed at `a87a40f` (DF39_PARTIAL); engine sha256 `4c796ba7…`.
- **Untouched refs.** `main` 2ac9caba (frozen, unchanged). Audit refs were read only:
  - `audit/dot` advanced during the run (MA48 active); dispositions pinned at `e9fc5869`.
  - `audit/df-f7-f14` `4e8644d3` was read for the F8/F14 gates.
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
