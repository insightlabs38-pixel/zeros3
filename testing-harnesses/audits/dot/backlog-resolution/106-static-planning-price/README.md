# DF135-I5: native static frame pricing versus exact sampled trials

Independent owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e` / engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. The current native planner's xdStaticSaving samples up to eight frames and applies a fixed ratio after cheap inflation checks. Test exact native static encoder trials on two/eight sampled frames against the actual whole native static-only published XD envelope; preserve exact native proof and digest, no new codec. Actual native static publication uses xdRecodeFrames with static=true and no LZRC to isolate the estimate in question.

| Panel | Actual static-only saving | Incumbent | 2 sample trials | 8 sample trials |
|---|---:|---:|---:|---:|
| Go source 1 | 13.61% | 6.31% | 12.50% | 13.65% |
| ELF type 1 | 6.49% | 6.83% | 3.90% | 6.18% |
| Go source 2 | 11.19% | 7.23% | 10.94% | 10.90% |
| ELF type 2 | 7.05% | 7.03% | 7.27% | 7.07% |
| Gateway CRD | 2.07% | 7.18% | 2.41% | 2.07% |
| CLDR dates | 0.00% | 6.24% | 0.00% | 0.00% |

Both the original planned and native published envelopes reproduce every target frame exactly. Native static encoder trials include the incumbent's exact operation equivalence validation. The sampled estimates use payload-weighted savings, so header varint changes cause small differences even when every frame is sampled. This is a frame-price study, not an actual new planner objective or full physical pack-cost claim.

Six alternating repetitions of each price arm per native envelope: current heuristic ~1.2–4.6 ms total, 2 trials ~13.8–62.1 ms, 8 trials ~36.7–264.9 ms. In this small diverse panel, mean absolute prediction error falls from about 3.8 to 0.76/0.11 percentage points, respectively. The more exact method is expensive: even 2 sampled trials roughly an order of magnitude slower than the existing price, and the stronger 8-frame arm roughly 20–60× slower. Existing heuristic materially misprices source and two structured panels, but a direct exact trial on every option would duplicate production encoding work.

## Disposition

Held. The original DF135 idea explicitly conditioned on near-DEFLATE encoder speed; exact sampled price work fails that cost criterion here. A useful next step is a cheap, validated source-family-independent feature regression trained on actual published frame prices, or a late exact price only among a bounded near-tied shortlist. Measure actual resulting candidate choices and plan/apply retained bytes, not just predictor error. The six honest panels are not enough for a new default or a format change.

Reproduce from the same actual public/repository corpora pinned in units 065/070/071/091/101. Set ZEROS3_PRED91_ROOT, compile the two tests with Go 1.27 and run TestBacklogPrice106. Complete receipts and source retained; no native or cumulative patch.
