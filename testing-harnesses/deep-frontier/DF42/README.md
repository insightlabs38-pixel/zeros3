# DF42 · Unified reconstruction and execution efficiency

**Verdict: DF42_PARTIAL.** One mechanism is adopted: served reads share immutable compiled delta programs across
requests. It confirms on a fresh holdout for its principal rule (warm delta reads 0.39x CPU) and for large, cold and
memory rules, but two frozen rules fail as written (R5 neutral-route CPU on two families; R7, whose signed-range
cohort turned out to read current pins, not deltas). All mandatory correctness gates pass.

## What repeated (Phase A, DF41 engine; `raw/phaseA/`)
- Each served request decoded the XD frames or ZW2/ZW3 segments it touched, then discarded them. Warm 4 KiB XD
  range 0.4-0.5 ms and ~1 MB alloc, 75% re-decoding (DF36's h-bin cost reproduces).
- Larger than DF36 saw: ZW3 history (50 MB native binaries, depth <= 3): 2.7 ms per 4 KiB, 75 ms per 1 MiB,
  4.1 s / 6.5 GB alloc per whole read, 60-80% segment decode at every level of the chain.
- CDC, pins and small text histories are near their floor (20-60 us warm 4 KiB); remote fetch is ~1x (DF36).

## Mechanism (DESIGN.md; `zeros3.go` "shared compiled XD frame programs (DF42)")
`xdProgCache` on the Store, 16 MiB: frames and segments compiled to 17 B per operation plus packed literal and
residual bytes. The key is a digest of the record's content-addressed piece list, plus frame and segment. Second
sighting admits; a request that continues the previous range of the same content admits at once. One leader per
key; a failed or canceled leader caches nothing. Only the served reader uses it. Proofs, verify, pricing and
planning never consult it, and maintenance purges it. No format, record or default-policy change.

## Frozen holdout h42 (FROZEN.md; 7 fresh families; `raw/h42/rules.txt`)
| rule | result |
|---|---|
| R1 exactness (every range/whole vs oracle; verify -deep per lane) | PASS (56/56 engine runs, all panel lanes) |
| R2 warm delta cells, geomean (<= 0.60; family <= 0.85) | **PASS 0.388**: hb-bin 0.15, hb-ver 0.19, hz-swc 0.39, hc-npm 0.57, ht-ts 0.68, hv-vue 0.79 |
| R3 r1m/whole delta (<= 1.00) / R4 cold delta (<= 1.05) | PASS 0.531 / PASS 1.012 |
| R5 non-delta routes per family (<= 1.07; all <= 1.03) | **FAIL**: hb-bin 1.079, hc-rnd 1.139; all 0.983 |
| R6 cache <= budget; maxrss geomean <= 1.05, worst <= 1.15 | PASS 0.991, worst 1.129 |
| R7 signed range4k-warm p50 (<= 0.85) | **FAIL 1.079**: the cohort reads current pins; hb-bin (current XD) 0.78, hb-ver history 4 KiB 0.10 |
Examples (CPU per read, inc -> cand): hb-bin XD hot 4 KiB 1,344 -> 105 us, whole 117 -> 19 ms; hb-ver history
4 KiB 551 -> 82 us; hz-swc ZW3 history hot 4 KiB 2,194 -> 353 us, sequential 64 KiB 10.2 -> 3.1 ms, whole
1.50 -> 0.93 s. Post-holdout (labeled): hb-bin's R5 miss reverses on 6 reps (0.96); hc-rnd keeps +19% on 3-250 us
cells whose code path is unchanged (D42-I9).

## Not changed / reviewed
DF24 rot: no violated proof path (LEDGER). Dot audit active (MA91): no CRITICAL; held LOW findings MA44-005 and
MA45-002..006 overlap the changed read code (to rebase when Dot completes). Remote prefix redesign: not needed.

## Qualification (engine `zeros3.go` 018bfc88…, test binary 46895a68…; `raw/qual`, `raw/authority`, `raw/race`)
- `scripts/validate.sh fast` PASS. Root-qualify (strict, full, `T1_TIMEOUT=40m`) PASS: 2244 = 1996 pass + 248
  policy skips, 0 failing; +10 DF42 tests, none removed, no PASS->SKIP; costs and `baseline-normal.tsv` refreshed.
- Authority PASS, both lanes. Native 109 pass, 11 skip. Retire-all hook 1887 pass, 237 skip, after one
  `prior-failure` acknowledgement (`raw/ack-authority.tsv`) of the pre-existing hook-only flake
  `TestFB03_ConcurrentSinksLinearizable`, reproduced here on both engines (DF41 13/40, DF42 14/40 under the hook;
  normal 0/40; `raw/flakes/`). G1 ledger PASS: 294 exempt tests, 36 invariants. Two new exemptions get explicit
  rules. Run 1 (`raw/authority-run1`) passed with no acknowledgement, but the ledger charged a helper's exemption
  to the wrong test. The call moved into the test, and everything was requalified on the new binary.
- Targeted race (`TestDF42*`, `TestDF36*`, DF16/DF25/DF30 lifecycles, `TestDF29*`, B8 concurrent reads and online
  maintenance, `TestDF19*`, `TestDF21*`): 33 pass, 10 env-gated skips, 0 failing. Fuzz `FuzzDF42Compile`: 342k
  execs, 30 s. Mutants 10/10 killed. Hook mode: all DF42 tests pass.
- `CGO_ENABLED=0 go build -trimpath zeros3.go` reproducible (`52320fce…`), standard library only. Identity:
  0b19341..HEAD has 20 commits, all authored and committed by insightlabs38-pixel, no trailers.
- Compatibility: no persisted state, format or fence. Both arms read the same lane stores in alternation.
- NOT RUN: full race, multi-hour lab, real cloud, process kills (no durable state), ZN7 and canonical-stream
  families (none in the dev or holdout cohorts).

## Next
DF43: program-cache budget vs chunk cache, heap owners, whole-read schedules for nested windowed bodies (D42-I2,
I4, I5). DF44: segment program decode and pack inflate on cold paths (D42-I3, I6).
