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
