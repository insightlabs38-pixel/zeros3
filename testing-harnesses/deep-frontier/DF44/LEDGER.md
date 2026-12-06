# DF44 LEDGER

## Claim
- Run token: 1f0026761809b8253b0dd2f6b4bd7b4b
- Claimed: 2026-12-06T06:24:50Z, lease until 2026-12-06T07:09:50Z
- Source: research/next 1d9128d5 (DF43 close, DF43_PARTIAL), engine 5f0c4694
- Frozen main: 2ac9caba60cc050a595cefef7b791aa718803c0e (untouched)

## Reconciliation (06:25-06:40Z)
- Predecessor: DF43 close `DF43_PARTIAL` at 1d9128d5 (engine 5f0c4694, test binary 083fc8a5). Baseline counts at
  DF43: root-qualify 2252 = 2004 pass + 248 skip; authority 1895 + 237, native 109 + 11, G1 PASS.
- Hand-offs read: D41-I3/I4 (cold pricing, cold delta payloads), D42-I3/I6 (cold segment decode, allocation), DF43
  handoff (codec scratch), DF35 (context CPU 1.6-3.1x, I1-I5), DF33 (cold context), DF40 (journal), DF30 (canonical).
- Audits (read-only): audit/dot 35cfa6fe (MA123 checkpoint; 842 findings, 0 CRITICAL, 1 HIGH MA17-001 maintenance
  gate, not in changed code); held by owner direction. audit/df-f7-f14 b965e7f6 (F21 close NEGATIVE_WITH_EVIDENCE).
  Overlap search (flate/deflate/preset/packCompressor/packPriceLen): LR60-001 (native pack preset token dictionaries,
  MEASURED_LOW_BENEFIT, no promotion) and resource findings MA43-003/MA49-006/MA59-004/MA63-002 (flate writer reuse
  in other subsystems); none touches the changed functions. No Dot patch applied.

## Phase A (DF43 engine; `raw/dev`)
- Small-object maintenance (g-small, 3,143 files): `encodePreset` 67% of CPU, stdlib `fillWindow` 58%, independent
  DEFLATE 11%. Hypothesis H1 (original): DEFLATE priming per record is the DF35 cost. Confirmed.
- Cold lane after maintenance: LZRC parse 65-78% of rebalance CPU; dictionary trials 26% (g-net). LZRC already uses
  a generation-stamped prepared dictionary, so H1 has no cold analogue; recorded as D44-I2/I3.
- Bytes: pack framing 22% and journal 9-19% of small-object stores after maintenance (D44-I1/I4).

## Development
- Screen (scratch package vs compress/flate L6, 2,000 Go source files 200 B-4 KiB): native preset 0.972-0.978x
  bytes, independent 0.987-0.988x, for chain depths 8-128; preset 29-36 us/record vs 136-178 us (stdlib).
  Two encoder defects found by random roundtrips before integration (distance limit for > 32 KiB records,
  fixed code canonicalized over 286 instead of 288 symbols); both have mutants.
- Dev A/B (2 alternating reps; `raw/dev/dev1-cmp.tsv`): maintenance CPU g-small 0.274x, g-net 0.448x, synth
  0.328x; allocation -2.04%, -0.27%, -1.10%; verify_deep True in all lanes.
- Decode cost (lab, 3,000 records): native streams inflate in 0.957x (no context) / 0.962x (context) the time.
- Checkpoint 0ef486a; frozen h44 at 49e885a (candidate zeros3.go 6f37d7ec).

## Confirmation (h44, frozen at 49e885a; `raw/h44`)
- R1, R2 (0.341), R3 (0.9865 small aggregate), R5, R7 PASS. R4 and R6 FAIL on H44-units allocation after cold
  (1.026). Post-holdout (labeled, `raw/posthold`): the incumbent spans 3.95-4.19 MB on that cell; 7-run medians
  4.084 (DF43) vs 4.059 MB (DF44). Recorded as D44-I7; the rules are not amended.

## Qualification (final engine 37dd5920, test binary 05f2440b)
- fast run 1: source map stale (renumbered with DF33 tocfix.py). Run 2: 3 fixture failures (GF7/DF2 translation):
  native small-record prices make raw blocks cheaper than translations (121 B block: 31 B vs 89 B stored), so no
  block translates. Engine decision correct; fixtures pinned to the stdlib coder via `pdSmallRecords`, new test
  TestDF44TranslationAtNativePrices (G1 rule added). Run 3 PASS (raw/fast/fast-final.log).
- Root-qualify PASS 2258 = 2010 + 248, +6 DF44 tests (raw/qual/added-removed.txt); costs/baseline refreshed.
- Authority attempt 1: hook 1900 + 237 + 1 fail (TestB4InFlightPutAcrossPass, signature b4_test.go:354). Reproduced
  under the hook at lane load: DF43 15/100, DF44 10/100; 0/75 each with two hogs only (raw/flakes). Resume with the
  `prior-failure` ack: hook 1901 + 237, native 109 + 11; g1_ledger exit 0 (295 tests, 36 invariants).
- Race (t1run, 65 selected): 58 pass, 7 skip, 0 fail. Fuzz 254k + 148k execs. Mutants 6/8, 2 equivalent.
- Static: gofmt/vet clean, std only, reproducible -trimpath 9216c844; DF43 binary deep-verifies a DF44 store.

## Close (08:00Z)
- Verdict DF44_PARTIAL. Adopted: prepared-context native DEFLATE for pack records <= 4 KiB (D44 mechanism).
  Unresolved: frozen R4/R6 (H44-units cold, D44-I7); cold LZRC parse and dictionary trials (I2/I3); framing (I1);
  journal (I4). No second codec mechanism implemented; the cold path was profiled and ranked only.
- Audits at close: audit/dot c5a8bd27 (842 findings: 1 HIGH, 29 MEDIUM, 0 CRITICAL; held); audit/df-f7-f14
  b965e7f6. main 2ac9caba untouched. Successor not launched.
