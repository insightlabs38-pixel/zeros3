# DF81 · Similarity discovery and delta option-generation economics

**Baseline:** `research/next` 22ab85f5 (DF79_COMPLETE). Host: 4 vCPU, Go 1.27.0. Cold A/B: `code/zeros3_df81lab_test.go.txt`
(`-tags df81lab`) over the DF53 families (dev, holdout, holdout2), base/cand interleaved, 2 reps, plus a base A/A.
Lifecycle A/B: `TestDF27Lifecycle` (eager) over the DF20 dev and holdout sets. Raw output is in `raw/`.

## Where the cost is (`raw/profile-*.txt`)
- Cold dev pass, 22.9 s CPU: matching 28% (`bestNear` 20%), trial encode 25% (v1 DEFLATE 1.4 s, residual 1.2 s, demote 1.5 s),
  index builds 22%, solve 11%. Feature extraction is 1.8%: Finesse-style features are not the bottleneck.
- Lifecycle: trials are 40% of background CPU, all fresh work (0 re-trials in 29 slices): more caching cannot remove it.

## Native changes
- **Lean frame payload (changes quality).** A frame with a residual program no longer DEFLATEs its plain version-1 program: the
  residual program won 96% of such frames (`raw/frames-dev.txt`). Only the in-memory envelope encoder is lean; ZW3 windowed
  segments keep the full search, and `xdEncOpts.full` keeps it as the test reference.
- **Encoder-supplied trial layouts (exact).** `xdEncodeOpsPol` hands each frame's decoded copies to `xdEncOpts.lay`, so `deltaOpt`
  lays a trial out without re-decoding it (primed frames still decode). `code/laycheck.diff` found 0 mismatches in 38,103 frames
  and 11.7M copies (`raw/laycheck*.txt`; the final candidate repeats dev with the same outcome hash).
- Producer identity regenerated: the `'O'`/`'P'` digests change, so cached options from the old encoder are rejected.

## Results (`raw/ab-*.txt`, `raw/plan-regret.txt`)
| set | CPU base → cand | encode s | applied bytes | store | plan objective |
|---|---|---|---|---|---|
| dev cold | 21.75 → 20.29 s (−6.7%) | −16% | +0.02% | −0.11% (plan cache) | +0.001% |
| holdout cold | 46.69 → 44.16 s (−5.4%) | −15% | +0.06% | −0.14% (plan cache) | −0.001% |
| holdout2 cold | 70.11 → 66.76 s (−4.8%) | −15% | +0.09% | +0.02% | +0.006% |
| DF20 dev lifecycle | bg 118.2 → 112.9 s (−4.4%) | | | final store equal; cache −0.13% | |
| DF20 holdout lifecycle | bg 66.5 → 62.8 s (−5.6%) | | | final store equal; cache −1.0% | |

- **Noise and coverage.** Base A/A spread on dev is ±2%; encode seconds come from rep 2 (rep 1 overlapped test runs). Encode and
  option counts and plan forms are identical, so no base is missed. RSS is in noise; lifecycle peak allocation is 0.1–0.7% lower.

## Rejected or deferred (`code/screens.diff`, `code/screen_*.py`)
- **Pruning trials by bytes or direction.** The selected job ranks first by bytes in 33 of 145 nodes; older bases win 66 times.
- **Raw-length resid/demote predictor.** Regret is +0.46 to +0.69% at every band.
- **Other screens.** A frame-payload memo would cover 2.2% of program bytes. A per-index presence filter was neutral end
  to end. A radix-order index build cannot keep drop and probe order.
- **Literature.** Ddelta's sampled anchors mean quality-changing sampled probing (`IDEAS.md`); Shilane and LoopDelta locality is
  already the verify shortlist; Odess was not openly available. perf-book ch. 2/13 set the A/A method and Amdahl ranking.

## Tests
- `zeros3_df81_test.go`: encoder copies equal decoded copies in every frame mode (primed included); against `full`, only frames the
  full search coded as v1 DEFLATE change, never to a smaller payload (+0.006% bytes); encoding is deterministic.
- 119 affected tests (DF16/24/25/27–30/32/43/45/50/53/54, B7, XDelta, DF81) pass natively (93 pass, 26 env-gated skips) and under
  `ZEROS3_G1_RETIRE_ALL=1` (91, 26). The first run caught a DF45 producer-closure gap, fixed with `xdEncOpts.lay`
  (`raw/regression.txt`). Source map updated; `toc_check` passes.

## DF80 interaction
Trial layouts never read through the remote path; they come from in-memory encoder output. Base loads and the `authProveContext`
proof decode still read through pack access, unchanged. Cached layouts (`'L'`) are unchanged.
