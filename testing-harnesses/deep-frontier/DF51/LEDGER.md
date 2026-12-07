# DF51 ledger

## Pins
- Source: research/next 75e1846b (DF50 close, DF50_PARTIAL); engine zeros3.go sha256 prefix de677b0e
- Frozen main 2ac9caba (untouched). Toolchain go1.27.0.
- Run token: 7e0041b31e748c297dd0f721ade17b94 (claimed 2026-12-07T21:12:55Z, lease 45 min)

## Milestones
- 2026-12-07T21:12:55Z claim (lease until 2026-12-07T21:57:55Z)
- 2026-12-07T21:26:08Z checkpoint (Phase A cold profile gnet; literal-price memo, lazy parse init, trial reuse; cold packs byte-identical) lease until 2026-12-07T22:11:08Z
- 2026-12-07T21:34:24Z checkpoint (lifetime-aware COVER knob: windows held by >= h sample records, exact 64-bit refinement;
  dev2 gnet h4 kept 4/5 cold dicts vs 0/5 incumbent, +1.5-2% alloc; dead-first screen refuses every shared dict)
  lease until 2026-12-07T22:19:24Z
- 2026-12-07T21:43:42Z checkpoint (dev3 shared-only h3/h4: gnet CPU 0.64-0.72 at +2-3% bytes, synth +24-28% bytes -> rejected
  as default; bounded-slack lifetime candidate built; dev4 running) lease until 2026-12-07T22:28:42Z
- 2026-12-07T21:52:22Z checkpoint (dev4/dev5 bounded-slack lifetime candidate negative: gnet 1.03-1.13x, logs 1.58-1.80x CPU,
  few keeps; profile: trials 55%, exact live-cover feed 20% without the dead screen. Lifetime code moved to
  code/lifetime-cover.patch. Pivot: staged dictionary trials (D51-D3); regret lab 51/51 same winner)
  lease until 2026-12-07T22:37:22Z
- dev6 (first cold, 3 reps): CPU geomean 0.861, packs byte-identical; dev7 churn gnet 0.832, logs 0.760.
  Proxy-ranked trials rejected (simproxy: work 0.91-1.44, regret); staged slack 32: 0 regret on 111 batches.
- 2026-12-07T22:11:03Z freeze h51 (FROZEN.md) before any h51 input; cand engine a9881da245d5d051; fast PASS; lease until 2026-12-07T22:56:03Z
- 2026-12-07T22:15:51Z h51 L1 done (5 reps): first cold CPU geomean 0.905, packs identical in all 7 families; L2 running;
  lease until 2026-12-07T23:00:51Z
- 2026-12-07T22:31:08Z h51 PASS R1-R7 (raw/h51/rules.txt): first cold CPU geomean 0.905, packs identical (7/7); churn CPU
  geomean 0.862, final alloc <= 1.0035, byte-time aggregate 1.0003. Golden LZRC digest test added (DF50
  digest 6971b35c computed on the DF50 engine). Mutants running. lease until 2026-12-07T23:16:08Z
- 2026-12-07T22:39:39Z mutants (raw/mutants.txt): M1 M3 M4 killed, M2 M5 equivalent, M6 survived (coverage gap); final source
  engine a9881da2 + tests b876bb9f; fast PASS (raw/fast); root-qualify running. lease until 2026-12-07T23:24:39Z
- 2026-12-07T22:50:52Z root-qualify strict PASS: 2307 = 2059 pass + 248 policy skip, +3 DF51 tests, none removed, no status
  change (raw/qual; test binary 0d08056b, production 46298582); costs and baseline refreshed; authority next.
  lease until 2026-12-07T23:35:52Z
