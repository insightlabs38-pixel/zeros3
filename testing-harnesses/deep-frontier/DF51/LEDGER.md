# DF51 ledger

## Pins
- Source: research/next 75e1846b (DF50 close, DF50_PARTIAL); engine zeros3.go sha256 prefix de677b0e
- Frozen main 2ac9caba (untouched). Toolchain go1.27.0.
- Run token: 7e0041b31e748c297dd0f721ade17b94 (claimed 2026-12-07T21:12:55Z, lease 45 min)

## Reconciliation (at claim)
- DF50 close 75e1846b DF50_PARTIAL (engine de677b0e; root 2056 + 248, authority 1947 + 237 / 109 + 11, G1 PASS).
  DF50's handoff pointed DF51 at the P logical/physical split; this batch follows its own prompt (context
  lifetime and cold CPU) and leaves D50-I1/I6/I9 to a later authorization (HANDOFF).
- DF48 README/LEDGER (compact memo rejected) over the DF45-48 HANDOFF; DF46's unrestricted cold-carry speedup is
  not a baseline (DF47 live-cover repair). DF47 contract read in code: `liveCovered` / `ctxCover` (16-byte
  windows of live carried records, record-joint rule, dead-first screen), unchanged by DF51.
- Highest-cost mechanism found (Phase A): LZRC coding of cold records and of DF33's dictionary trials; trials
  exceed record coding on JSON first passes and dominate small churn batches. The suggested lifetime-aware
  selection was tested first (D47-I1) and did not survive (dev2-dev5).
- Duet audit/df-f7-f14 at 50ec6ae2 (F24 close LIMITED): nothing on compression contexts; F24-001 (versionId on
  GET/HEAD/DELETE) is outside DF51's paths, not imported.

## Decision ledger
- D51-A1 dictionary refusals under churn: 978-1502 uncovered bytes per DF33 dictionary (dev debug); exact shared
  refinement leaves 4-63; survival needs >= 4 holders per window at ~11% record death per epoch.
- D51-A2 dead-first screen refuses every shared-content dictionary by design; without it the exact feed costs
  20% of CPU on repetitive JSON (dev5 profile).
- D51-A3 trials: 22% (gnet) / 43% (JSON) of a first cold pass, ~55% of churn-epoch cold CPU on JSON.
- D51-D1 adopted: literal-price memo, lazy node reset (byte-identical; golden test).
- D51-D2 adopted: winner's probe codings reused for block 0 (byte-identical packs in dev6 and h51).
- D51-D3 adopted: staged trials q=4, slack 1/32, >= 8 blocks (0 regret on 111 matrix batches, 51/51 real).
- D51-R1 rejected: shared-only COVER (h3/h4): +2-27% bytes (dev3).
- D51-R2 rejected: bounded-slack shared candidate (8-pass or core): 1.02-1.80x CPU, few keeps (dev4, dev5).
- D51-R3 rejected: proxy-ranked trials (depth 4/2/1): 0.91-1.44x trial work, regret (simproxy).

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
- 2026-12-07T23:01:28Z heartbeat (authority lanes running; reconciliation and decision ledger written) lease until 2026-12-07T23:46:28Z
- 2026-12-07T23:14:30Z authority PASS without acknowledgement: hook 1950 + 237, native 109 + 11 (109 reused from the same binary identity); G1 ledger exit 0 (314 tests, 36 invariants); targeted race running. lease until 2026-12-07T23:59:30Z
- Targeted race attempt 1 (raw/race-attempt1, engine a9881da2): 66 selected, 42 pass, 11 skip, 13 fail, all one
  real data race in D51-D3: when DF23's candidate is nil, two candidates shared coded[nil] and wrote the same
  slots concurrently (identical bytes, so no output effect; h51 packs were identical). Fix: codings keyed by
  candidate index; a nil candidate past index 0 is no longer coded (its cost was never judged). Engine
  e240c249 (producer table and source map regenerated). Every lane reruns on e240c249.
- 2026-12-07T23:28:07Z race fix; targeted race rerunning on e240c249. lease until 2026-12-08T00:13:07Z
- 2026-12-07T23:37:45Z e240c249: targeted race 66 selected: 55 pass + 11 skip, 0 races (raw/race); post-holdout L1 one rep
  (labeled, not a gate): packs identical to DF50 and to the h51 candidate in 7/7 families; fast PASS (raw/fast).
  a9881da2 receipts kept as raw/*-a9881da2. root-qualify next. lease until 2026-12-08T00:22:45Z
- 2026-12-07T23:47:54Z root-qualify strict PASS on e240c249: 2307 = 2059 + 248, +3 DF51 tests vs DF50, none removed, no status change (raw/qual; test binary b09ae43d); costs and baseline refreshed; authority running. lease until 2026-12-08T00:32:54Z
- 2026-12-07T23:58:05Z heartbeat (authority hook lane running on e240c249) lease until 2026-12-08T00:43:05Z
- 2026-12-08T00:08:35Z authority run on e240c249 interrupted by this session's job time limit (exit 130: 1928 pass, 220 skip, 39 canceled, 0 failing; raw/authority-interrupted); resumed with the same identity and output. lease until 2026-12-08T00:53:35Z
- 2026-12-08T00:14:41Z authority PASS on e240c249 without acknowledgement (resumed run): hook 1950 + 237 (332 fresh, 1855
  reused from the same binary identity), native 109 + 11; G1 ledger exit 0, 314 tests, 36 invariants
  (raw/authority). Static PASS (raw/static.txt, raw/static-imports.txt): gofmt, vet, stdlib only, import block
  identical to DF50, CGO_ENABLED=0 -trimpath build, reproducible 472269e2, source and test maps, identity of 17
  commits in 75e1846b..HEAD, 0 trailers. Compat (raw/compat, H51-perl): DF50 and DF51 binaries deep-verify
  each other's cold LZRC stores (8/8 steps ok); the cross repack -recompress steps rewrote no pack (not
  exercised).
- Qualification at final source e240c249 (zeros3_df51_test.go b876bb9f; test binary b09ae43d, production
  binary 71401617): fast PASS (raw/fast); root-qualify strict PASS 2307 = 2059 + 248 (raw/qual); authority
  PASS (raw/authority); targeted race 66: 55 pass + 11 skip, 0 races (raw/race; TestDF35 excluded: D47-I7
  test-only race, path unchanged); mutants raw/mutants.txt (on a9881da2; M5 pattern updated for e240c249).
- NOT RUN: fuzz (no new parser, frame or format), SIGKILL (no new durable state or publication boundary; DF46/
  DF47 kill tests pass in the root suite), full race, multi-hour lab, remote/WAN and real cloud (remote code
  unchanged), cross-binary rewrite (above).
- Duet at close: audit/df-f7-f14 50ec6ae2 (F24 close LIMITED), unchanged since claim; nothing imported.
  main 2ac9caba untouched.
- 2026-12-08T00:14:54Z close: DF51_PARTIAL (lease released)
