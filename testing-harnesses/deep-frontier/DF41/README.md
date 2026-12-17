# DF41 · Convergent optimization and destination-aware representation economics

**Verdict: DF41_PARTIAL.** One planner/scheduler mechanism is adopted. It removes the lock-in that still exists on
the current engine. On the fresh holdout it fails one frozen rule (R2, esw-wasm bytes, below); every other rule
and the correctness gates pass.

## Answers
- **Lock-in is a stale constraint, not a poor search start.** Incumbent search, a search from a virtual all-CDC
  start over the same options and inventory, and exhaustive enumeration find the same bytes on every reproduced
  store (0 B regret; objective -0.05%, read term only). F19's DF32 lock-ins on ng-mjs and pdfw-js no longer occur.
  What remains is ordering: a pruned or deleted version's record, not yet collected, pins its base as a root (`extDep`),
  and nothing re-plans the family after collection (F19 dev: +56% on esb-elf, the whole +8.3% store gap). After
  `gc`, the incremental state plans 0.3% *below* a from-CDC rebuild.
- **Mechanism (DESIGN.md).** The optimizer prices a *released start* for each constrained partition: the same search
  on a separate evaluation with the outside depths lifted, against the real inventory and transition writes. It
  reports `blocked` (gap net of writes and reads), never publishes the result, and restores the graph. The DF27
  scheduler then makes those families due once a maintenance pass has collected the blocking records, and a history
  prune notes its keys. Multi-start from CDC in every partition: no gain, not adopted.
- **Cold destination.** Under the real cold writer (LZRC + pack dictionaries) delta savings are 0.78-0.80x the hot
  prediction. 3 of 52 decisions flip, worth 8.6 KB (0.06% of cold savings). The remedy is not worth its cost now
  (DF44). Delta payloads do not shrink in cold packs at all (D41-I4).
- **Work avoidance.** On the F19 holdout, 37.6% of first-pass plan CPU goes to zero-saving families. Gating DF34's
  forced root candidate on sketch evidence saves 5-8% (random controls only, same bytes). It is not adopted:
  it would exclude permanently on a deterministic sketch (D41-I5/I6).

## Frozen h41 confirmation (`raw/h41/rules.txt`; fresh npm families, 2 interleaved reps)
| rule | result |
|---|---|
| R1 exactness (verify -deep, 1651+ versions read by SHA-256) | PASS, all 24 lanes |
| R2 escape / no per-family byte regression | **FAIL**: sass-js locks in under base (1,082,483 vs 1,018,853 B available) and the candidate escapes in both reps (1,018,019 B; hot -5.5%, cold -4.4%). But esw-wasm ends at +1.5% modeled bytes (6,104,920 vs 6,015,283; hot +1.2%), at a 1.5% lower planner objective (more read-cheap form). The extra re-plan after a prune reached a different local optimum. |
| R3 whole-store drained bytes <= 1.005 | PASS: trace 1.000, native 0.998 (cold 0.983-0.995) |
| R4 CPU | PASS: whole 0.95-0.98; per family 0.94-1.15 (esw-wasm 1.148, sass-js 1.123 = +0.45 s for the escape) |
| R5 peak RSS | PASS: geomean 0.991, worst 1.047 |
rsp-node (50 MB, windowed path) and mdi-json: no lock-in, identical under both arms.

## Engine (`zeros3.go`)
`rgGraph.extBy`, `releasedSearch`, `releaseGaps`, `OptimizeReport.Blocked`; `optSched.block/release/noteScope`,
release after each maintenance pass, a prune note in `commitPruneFrame`. No format or persistent change. Tests:
`zeros3_df41_test.go` (released start, release rules and bound, prune notes, shared open); 9/9 planner and scheduler mutants killed, plus the shared-open fix mutant.

## Also fixed: pre-existing DF40 race (blocked the strict gate)
`TestFB01SharedOpenDuringWrites` failed root-qualify. The cause is DF40's lazy compact fence: a read-only open loads
FORMAT.json, the live owner raises the feature, and the reader then meets the owner's first compact frame and refuses
replay. DF40's engine fails it 15/200 under load. `refreshSharedFormat` re-reads the format once for read-only opens
only (same store ID, fully supported). `TestDF41SharedOpenAfterFormatRaise` reproduces the race deterministically
through a new open hook. Fixed engine: 0 failures in ~200 runs alone and under load. This fix is not part of the
frozen A/B identity (7b75af0f). It touches only open/replay, not the planner or the scheduler.

## Qualification (final engine `7b464621...`, test binary of `raw/qual`)
- `scripts/validate.sh fast` PASS. Root-qualify (strict, full, `T1_TIMEOUT=40m`) PASS: 2234 = 1986 pass + 248 policy
  skips, 0 failing. It adds 4 DF41 tests; none removed, none PASS->SKIP. Costs and `baseline-normal.tsv` refreshed.
- Authority PASS in both lanes. Native: 109 pass, 11 skip. Retire-all hook: 1877 pass, 237 skip, after one
  `prior-failure` acknowledgement (`raw/ack-authority.tsv`) of DF40's known hook-only flake
  `TestFB03_ConcurrentSinksLinearizable`, reproduced here on both engines (DF40 14/40, DF41 10/40;
  `raw/flakes/`). G1 ledger PASS (292 exempt tests, 36 invariants; `raw/authority/g1_ledger.txt`).
  `TestDF41ReleaseAfterCollection` is classed `cdcbaseline`. `TestB4InFlightPutAcrossPass` failed once in authority
  run 1: a pre-existing hook-only artifact (DF40 10/150, DF41 12/150 under the hook and load; 0/150 normal).
- Targeted race (`TestDF41*`, `TestDF27*`, `TestFB01SharedOpenDuringWrites`) PASS. Mutants 10/10 killed.
  `CGO_ENABLED=0 go build -trimpath zeros3.go` OK, reproducible build OK, identity check of 71441eeb..HEAD OK.
- NOT RUN: full race, fuzz (no new parser or format), multi-hour lab, real cloud, process-kill cuts (no new durable
  state; the scheduler table is in memory and rebuilt as whole-store due on open).

## Files
LEDGER, METHOD, FROZEN, DESIGN, IDEAS (D41-I1..I10), REPRODUCE; `code/` (lane, diag, cold, work-map harnesses,
fetch/trace/A-B/summary scripts, F19 reader copies); `raw/phaseA`, `raw/phaseC`, `raw/h41`, `raw/qual`.

## Next
DF42 should take D41-I7 (changes reported but not applied) and read-cost calibration. The esw-wasm
bytes/read trade (R2) is a MigrationWeight / ReadWeight question. DF43: plan-cache wholesale eviction (D41-I8). DF44:
cold pricing (I3/I4).
