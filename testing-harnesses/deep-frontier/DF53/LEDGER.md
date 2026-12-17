# DF53 ledger

## Pins
- Source: research/next 804fa8ab (DF52 close, DF52_PARTIAL); engine zeros3.go sha256 prefix b79f37c7
- Frozen main 2ac9caba (untouched). Toolchain go1.27.0.
- Run token: 71e6bcf9157e96cfdc2fe62ea20e67b4 (claimed 2026-12-08T02:55:31Z, lease 45 min)

## Milestones
- 2026-12-08T02:55:31Z claim (lease until 2026-12-08T03:40:31Z)
- 2026-12-08T03:02:39Z Phase A: DF39 integrated optimize, index builds 54% of CPU, apply re-indexing ~24% (D43-I7). Checkpoint: retained option programs (engine da5fca6a), apply 1.31-1.65 s -> 0.52-0.61 s, same outcome (lease until 2026-12-08T03:47:39Z)
- 2026-12-08T03:15:15Z checkpoint: D43-I4 predicted long-ranking singles matched base-major (warmPass pass 2); dev npm histories optimize CPU 29.0 -> 22.2 s, same outcome; engine c53d30f5 (lease until 2026-12-08T04:00:15Z)
- 2026-12-08T03:21:18Z checkpoint: union trial programs matched over verifyShortlist's index; dev CPU 28.8-32.2 -> 20.9-21.4 s; engine ab52d650 (lease until 2026-12-08T04:06:18Z)
- 2026-12-08T03:23:21Z freeze h53 before any h53 input; candidate engine ab52d650 (lease until 2026-12-08T04:08:21Z)
- 2026-12-08T03:32:51Z h53 FAIL (R4 peak RSS three 1.058 > 1.05); R1-R3, R5-R7 PASS (CPU geomean 0.661); raw/h53. Revision D53-R1 (bounded compact pass-2 trials) next, fresh confirmation h53b required (lease until 2026-12-08T04:17:51Z)
- 2026-12-08T03:38:47Z revision D53-R1 (compact bounded pass-2 trials, unselected programs dropped): three RSS 0.91x, CPU 0.66x (post-holdout dev); freeze h53b before any h53b input; engine 8b2a78ed (lease until 2026-12-08T04:23:47Z)
- 2026-12-08T03:59:24Z h53b: R1-R6 PASS (CPU 0.755, wall 0.814, RSS 0.806, synthetic 0.740), R7 FAIL (markdown-it warm 1.345: GC pacing, equal work, equal with GOGC=off; raw/h53b/r7-diagnosis.txt). Adopted as a qualified tradeoff -> PARTIAL. Qualification next (lease until 2026-12-08T04:44:24Z)
- 2026-12-08T04:15:37Z final engine 010d6850 = h53b candidate 8b2a78ed + test hooks (rgPredictBytes var, rgPredictTamper, preDropped counter); mutants 10/10 killed (raw/mutants.txt); qualification next (lease until 2026-12-08T05:00:37Z)
- 2026-12-08T04:21:22Z engine 90cf37a0: source map shifted (toc_check PASS); DF45 producer table regenerated (C D E O P R S change identity: one cold plan on upgrade); fast PASS (raw/fast); root-qualify started (lease until 2026-12-08T05:06:22Z)

## Decisions
- D53-D1 adopt retained option programs (apply re-encodes from the trial's program over fresh bytes; envelope
  digest + decode proof decide). Alternatives: retain trial blobs (DF39 RetainDeltaPlans: memory per option,
  trusts the trial's bytes), keep planning tables until apply (16-32 MiB per base).
- D53-D2 adopt predicted long-ranking trials (D43-I4) with shared pure selection `rgPickSingles`. Alternative:
  speculative trials for every verified base (up to 2x MatchLocal work); larger LRU budget (memory).
- D53-D3 adopt union trials over verifyShortlist's index.
- D53-R1 (after h53 R4 FAIL) compact pass-2 trials (16 B/op) within 32 MiB per block; unselected programs dropped at
  apply. Fresh confirmation h53b.
- R7 (h53b) FAIL retained as a qualified tradeoff: GC pacing in the in-process warm pass (raw/h53b/r7-diagnosis.txt).
- Not selected: cold LZRC (DF51 residual is the coder itself), D42-I5 nested reads (not remeasured), canonical paths.

## Dispositions
- D43-I4 resolved by D53-D2 (rankings > Candidates). D43-I7 resolved by D53-D1. D51-I3/I6, D42-I5 carried (IDEAS).
- 2026-12-08T04:36:08Z root-qualify attempt 1 on 90cf37a0 FAIL: TestDF45ProducerMutations (encoder edit moved kinds D/E: verifyShortlist called pairCachedSet, a P-key root). Fixed by dropping that check (union trials are matched only on an estimate miss); table regenerated (D E O P move vs incumbent C D E O P R S); engine 2be3f56d fast PASS; root-qualify attempt 2 (raw/qual-attempt1-90cf37a0 kept) (lease until 2026-12-08T05:21:08Z)
- 2026-12-08T04:45:26Z root-qualify strict PASS on 2be3f56d: 2320 = 2072 pass + 248 policy skip (+5 TestDF53*, none removed, no status change; test binary 02e2e80c, production 1e53b49d); costs and baseline refreshed; authority next (lease until 2026-12-08T05:30:26Z)
- 2026-12-08T04:56:02Z heartbeat (authority running); README/HANDOFF drafted (lease until 2026-12-08T05:41:02Z)
- 2026-12-08T05:03:47Z authority PASS without acknowledgement on 2be3f56d (test binary 02e2e80c): hook 1963 + 237, native 109 + 11 (109 reused from the same binary identity); G1 ledger exit 0 (316 tests, 36 invariants; raw/authority/g1-ledger.txt); targeted race next (lease until 2026-12-08T05:48:47Z)
- 2026-12-08T05:10:30Z targeted race (t1run -mode race, 9 optimizer families incl. TestDF53/43/45/39/B7, 30m per test): 65 selected,
  60 pass + 5 skip, 0 failing, 0 DATA RACE (raw/race); static PASS (raw/static.txt: gofmt, vet, stdlib only, no new
  imports vs DF52, CGO_ENABLED=0 -trimpath build ebf2db98, reproducible 6072857f, source maps, identity 14 commits, 0 trailers)
- 2026-12-08T05:10:30Z close: DF53_PARTIAL (lease released). Final engine 2be3f56d, test binary 02e2e80c, production 1e53b49d.

## Final identities
- zeros3.go 2be3f56dada3d82e65cd23263fbb9f14a2eaa34dcdd52c5deaafd40c4e456001; zeros3_df53_test.go 8b7832fa
- h53 candidate ab52d650 (FAIL R4), h53b candidate 8b2a78ed (FAIL R7 only); incumbent b79f37c7
- NOT RUN: fuzz (no new parser/format), SIGKILL/ENOSPC (no durable change), real cloud/WAN, multi-hour lab, full race;
  nested reconstruction (D42-I5) and canonical paths not remeasured.
