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
