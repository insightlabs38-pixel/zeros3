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

## Frozen confirmation (h42, `raw/h42/`)
- Freeze `a74060d2` pushed 01:01Z; h42 first fetched 01:01:27Z (all 7 families, none skipped; `manifest-h42.tsv`).
- Run `code/h42.sh`: panel inc rep 1 (lanes kept), 4 engine-only reps alternated, panel cand 1, cand 2, inc 2.
  Deviations: the remote lane of panel inc rep 1 failed on a missing scratch directory (harness setup, before any
  read) and was rerun after the sequence (`panel-inc-1b-remote.log`); a ~20 s `go vet` overlapped panel inc rep 1
  at ~01:02:40Z (can only have slowed incumbent rows).
- Rules (`raw/h42/rules.txt`, `panel-rules.txt`): R1 PASS, R2 PASS (0.388), R3 PASS (0.531), R4 PASS (1.012),
  R5 **FAIL** (hb-bin 1.079, hc-rnd 1.139 > 1.07; all 0.983 <= 1.03), R6 PASS (maxrss 0.991, worst 1.129),
  R7 **FAIL** (range4k-warm p50 1.079: that workload reads current objects, pins in 5 of 6 families; remote GETs
  25 vs 26, bytes equal).
- Post-holdout, labeled (`raw/h42/posthold-r5.jsonl`, 6 reps, inc / cand / cand with the cache disabled, cdc+pin
  routes only): hb-bin cand 0.957, cache-off 0.986 (the R5 miss was noise); hc-rnd cand 1.19 mean / 1.20 median,
  cache-off 1.05 / 0.96 on cells of 3-250 us. hc-rnd has no delta record: its reads run identical source. Part is
  real but outside served reads: `purge` clears the 147 KB sighting FIFO eagerly (+~5 us per r4k-cold read, which
  purges every read; production purges only in maintenance). The rest is unresolved (D42-I9).

## Qualification
- root-qualify run 1 (`raw/qual-run1`, test binary 5837a106): PASS 2244 (1996 + 248). Authority run 1
  (`raw/authority-run1`): PASS with no acknowledgement. The G1 ledger then failed: `TestDF42ScanAdmission` showed as
  an unexplained exemption. The ledger assigns `g1CDCSpecific` by source position, and the call sat in a helper
  defined after that test. The call moved into `TestDF42WindowedShared` (same runtime behaviour), giving the new
  test binary 46895a68.
- Final: `fast` PASS; race 33/0 fail; root-qualify PASS 2244 (1996 + 248); authority hook lane 1 failure,
  `TestFB03_ConcurrentSinksLinearizable`, with DF41's signature ("chunk … is not readable outside the retired
  packs"). Reproduced under the hook on the DF41 engine 13/40 and DF42 14/40, normal 0/40. Acknowledged
  `prior-failure` with that evidence; the rerun of the same command PASS. G1 ledger PASS (294 tests, 36 invariants).
- Close: costs-normal and baseline-normal refreshed from `raw/qual`. Lease released by the close commit.
