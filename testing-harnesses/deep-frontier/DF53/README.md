# DF53 · First-pass optimization: one anchor index per base per pass

**Verdict: DF53_PARTIAL.** The optimizer's first pass rebuilt the same anchor indexes several times per base.
Three exact native mechanisms remove most of those rebuilds. On a fresh frozen holdout of authentic npm release
histories (h53b), first-pass optimize CPU is **0.755x** (wall 0.814x, peak RSS 0.806x). The same holdout's
synthetic DF39 lanes are 0.740x. Records, store bytes and reads are identical.
It is PARTIAL because two frozen rules failed and were not waived:
- h53 failed R4 (three.js RSS 1.058x). The cause was repaired (D53-R1) and then confirmed on fresh h53b.
- h53b failed R7: markdown-it's in-process warm second pass was 1.345x (+0.07 s). The work is equal and so is the
  CPU with GOGC=off, so this is GC pacing. It is kept as a qualified tradeoff.
- Nested reconstruction and canonical paths were not remeasured.
Engine `zeros3.go` `2be3f56d…`; DF52 `b79f37c7…`. [Design](DESIGN.md) · [Method](METHOD.md) · [Frozen](FROZEN.md) ·
[Ledger](LEDGER.md) · [Ideas](IDEAS.md) · [Reproduce](REPRODUCE.md) · [Handoff](HANDOFF.md)

## Phase A (incumbent; raw/dev)
- DF39 synthetic workload: index construction was 54% of process CPU, and apply re-indexing (D43-I7) was 24%.
- Authentic dev histories (lodash/moment/jquery, 9-12 versions per file): long-ranking trials (D43-I4) rebuilt
  indexes through a 48 MiB LRU that holds ~3 of the 4 bases each target needs. That was 405 builds for 181
  records and 21% of CPU.
- Cold LZRC pass (GOROOT/src/net): parse 65%, find 29%, unchanged since DF51. Not selected.

## Mechanisms (DESIGN.md; no format, retention, deletion or authority change)
- **D53-D1**: each trial's match program is retained compactly. Apply re-encodes from it over fresh verified
  bytes. The envelope digest must match the plan, and `authProveContext` still decodes the record before
  publication. On any mismatch, apply falls back to matching.
- **D53-D2**: long rankings' singles are predicted with `verifyShortlist`'s own pure selection (`rgPickSingles`).
  Their trials are then matched base-major in a second pass. A wrong prediction costs work, never an option.
- **D53-D3**: union trials reuse the index `verifyShortlist` built to estimate the set.
- **D53-R1** (after h53): predicted trials are compact (16 B/op), capped at 32 MiB per block. Unselected
  programs are dropped at apply.

## Confirmation (FROZEN.md written before each holdout; raw/h53, raw/h53b)
| rule | h53 (three vue chart.js d3 handlebars) | h53b (react-dom bootstrap axios rxjs markdown-it) |
|---|---|---|
| R1 exact outcome, reads, deep verify | PASS | PASS |
| R2 first-pass CPU (gm <= 0.90) | 0.661 PASS | 0.755 PASS (0.668-0.871) |
| R3 wall (gm <= 0.95) | 0.716 PASS | 0.814 PASS |
| R4 peak RSS (each <= 1.05) | FAIL three 1.058 | 0.806 PASS (max 1.019) |
| R5 synthetic CPU (gm <= 0.95) | 0.722 PASS | 0.740 PASS |
| R6 store bytes (+-0.2%) | PASS | PASS |
| R7 warm 2nd pass CPU (each <= 1.05) | PASS (max 1.028) | FAIL markdown-it 1.345 |

## Correctness and qualification (LEDGER)
- `TestDF53*` cover: outcome equal to the control, tampered programs, wrong/empty/foreign predictions, a tiny
  prediction budget, cached-estimate prediction, program bounds and budget. Mutants: 10/10 killed.
- Plan-cache producer kinds C D E O P R S change identity (DF45 table regenerated). Upgrading costs one cold plan.
- Root attempt 1 failed `TestDF45ProducerMutations`: a P-key builder inside `verifyShortlist` coupled the shortlist
  kinds to the encoder. That was fixed, and the failed evidence is kept in raw/qual-attempt1-90cf37a0.
- Final engine 2be3f56d (test binary 02e2e80c, production 1e53b49d): fast PASS; strict root-qualify PASS
  2320 = 2072 pass + 248 policy skip (+5 DF53, none removed, no status change; costs and baseline refreshed);
  authority PASS with no acknowledgement (hook 1963 + 237, native 109 + 11); G1 ledger exit 0 (316 tests,
  36 invariants); targeted race 65: 60 pass + 5 skip, 0 races; static PASS (gofmt, vet, stdlib only, no new
  imports, reproducible build 6072857f, source maps, identity, 0 trailers).
- The h53b candidate was 8b2a78ed. The final engine differs from it only in test hooks, the regenerated producer
  table, the source map and the removed P-key check. Post-holdout outcome digests of the final engine (raw/post-holdout.txt) equal the frozen runs on DF39 seed 1, dev,
  markdown-it and d3.
- NOT RUN: fuzz (no parser or format), SIGKILL (no durable change), real cloud/WAN, multi-hour lab, full race.
