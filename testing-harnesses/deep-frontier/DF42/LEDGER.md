# DF42 ledger

- **Run.** Token `479ae7558e80edc37811b759d07fb624`; branch `research/next`; claim `99900308` (23:44Z 2026-12-05),
  lease 45 min, heartbeats as empty fast-forward commits (plumbing, only when local == remote). Identity
  insightlabs38-pixel <insightlabs38@gmail.com>, no trailers.
- **Start.** DF41 closed `0b19341d` (DF41_PARTIAL, engine sha256 `7b464621…`). No earlier DF42 artifacts existed.
- **Untouched refs.** `main` 2ac9caba; audit refs read only: `audit/dot` 697104ad (MA91 active: hold stands; no
  CRITICAL; MA17-001 HIGH previously fixed; Dot LOW MA44-005 and MA45-002..006 touch `authDeltaBody`/`authWinBody`
  read code changed here: held, overlap recorded, to be rebased when the audit completes), `audit/df-f7-f14`
  b965e7f6 (F21 closed NEGATIVE_WITH_EVIDENCE; F20/F21 concern plan-cache and retention economics, not reads).

## Phase A (DF41 engine, development data)
- Panel smoke and attribution (`raw/phaseA/`): warm XD 4 KiB range 0.4-0.5 ms CPU and ~1 MB alloc, 75% re-decoding
  the frame (DF36's h-bin cost reproduces: 476 us vs DF36's 277 us on the same family, the host differs);
  ZW3 history (rsp-node, depth <= 3) 2.7 ms per 4 KiB, 75 ms per 1 MiB, 4.1 s and 6.5 GB alloc per 50 MB whole
  read, 60-80% segment program decode at every level. Pins, CDC: 20-50 us warm 4 KiB, unchanged since DF36.
- DF24 rot finding reviewed (`DF24_ROT_SAMEPROCESS=1` fails on the incumbent): the encoder takes its base bytes
  through the serving chunk cache, but the published delta's base is an authority delta whose own body is intact
  and the proof (`authProveWithOutput`, scan context, no serving cache) reads storage and checks the target
  digest. No violated proof path; the test's assertion is stricter than the invariant. Not changed.

## Phase B (mechanism; DESIGN.md)
- `b87536d5` XD frames, `3852f7e` windowed units + scan admission. Plan change: the prompt's candidate list put
  the XD frame cache first; Phase A showed ZW3 history the larger cost, so the same compiled form was extended to
  windowed units before freezing. First-sighting compile cost +8% on cold XD reads -> compile only from the
  second sighting (cold now allocation-identical). Sequential 64 KiB scans gained only 26% under second-sighting
  -> exact continuation detection admits on first sighting (40-55%).
- Tests `zeros3_df42_test.go` (8 functions); mutants 10/10 killed (`raw/mutants.txt`). Delta/windowed/authority/
  rep suites (`TestDF16|25|29|30|36|42|B5|B8|Auth|Rep|DF19|21|22|23|35|Loc`) PASS (547 s).
- Dev A/B (`raw/phaseA/ab-dev*.jsonl`, 2 reps): warm delta cells geomean 0.40, large 0.57, cold 0.96; non-delta
  routes 1.00-1.12 per family with 2 reps, 0.98-1.04 on 3-4 rep reruns -> FROZEN uses 4 reps.

## Freeze
- Source map line numbers updated (comments only) before the freeze; `scripts/validate.sh fast` PASS.
- Frozen identities: `raw/frozen-identities.txt` (candidate `zeros3.go` 018bfc88…).
