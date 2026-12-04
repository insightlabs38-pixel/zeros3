# LR9: can exact pack stages benefit from size-first work?

**NEGATIVE_WITH_EVIDENCE.** On the pinned DF32 engine, none of three size-priority arms improved compressed preparation p95 by the frozen 10% in both source media on two of the three held-out families. Retain the code and receipts; keep FIFO in the engine.

## What ran
- Read and exported five full papers, including two FAST 2027 spring prepublications. [Methods and transfer limits](SOURCES.md).
- Compared FIFO with stable geometric size bins, exact size sort, and size bins limited to contiguous cohorts of 16. All use the existing atomic worker pool, stock pack codec, 64-record/8-MiB windows, write order, error precedence and seal path. Work dispatch only is changed.
- Development used the DF32 repository snapshot. Holdout used pinned Go, Kubernetes and CPython tarballs; first ≥12 MiB of eligible archive members, split using native CDC and deduplicated by full digest. RAM clones and warm section reads from a real file were tested; no device-cold claim. Same-size/unequal-cost, late heavy records and tiny inputs were explicit controls.
- 1,200 physical pack samples at four/two workers reproduce the exact stock SHA in each lane. A verified baseline pack was reopened per lane/worker; matched output does not require reopening every byte-identical trial. Four race-enabled checks qualified permutation, failure precedence and cancellation. See [reproduction](REPRODUCE.md) and [frozen design](lab/DESIGN.md).

## Main result
Four-worker, compressed, exact size sort; median of paired percent changes:

| Held-out corpus | Preparation p95 in RAM | Preparation p95 via warm file | Stage wall via warm file |
| --- | ---: | ---: | ---: |
| Go | −8.71% | +1.33% | −10.61% |
| Kubernetes | +1.48% | −7.61% | −2.84% |
| CPython | −16.49% | +1.37% | −4.07% |

CPython size bins also cut in-RAM preparation p95 14.28% (11/12 pairs), but raised warm-file p95 6.48%. The size-blind control and tiny bypass varied materially even between identical dispatch orders, so isolated p95 wins are not promotion evidence. Four-worker warm-file preparation failed the gate for all arms. There is no tested foreground S3 improvement claim.

## Why the mechanism is limited
The posthoc model replays greedy worker dispatch using isolated native codec timings. Perfect cost-informed ordering trims 4.88–9.66% in modeled total preparation across the four-worker held-out families; exact byte size comes within 0.15 percentage points on these receipts. A synthetic same-size skew can hide ~10% from size entirely. This explains WHY better prediction alone is a weak next bet for the authentic lanes, not why wall-time jitter occurred. The model excludes I/O, contention and writer overlap. Do not make the queue larger based on these results.

The more promising next experiment is a fixed-byte scheduler with writer progress on already completed ordered prefixes, or online foreground-budget control. Compare memory, source locality, cancellation and recovered state before implementation. The present negative leaves all engine/default behavior untouched.
