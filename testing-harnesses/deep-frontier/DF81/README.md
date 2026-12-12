# DF81 · Similarity discovery and delta option-generation economics

**Baseline:** `research/next` 22ab85f5 (DF79_COMPLETE). Host: 4 vCPU, Go 1.27.0. Cold A/B: `code/zeros3_df81lab_test.go.txt`
(`-tags df81lab`) over the DF53 families (dev, holdout, holdout2), base/cand interleaved, 2 reps, plus a base A/A.
Lifecycle A/B: `TestDF27Lifecycle` (eager) over the DF20 dev and holdout sets. Raw output is in `raw/`.

## Where the cost is (`raw/profile-*.txt`)
- Cold dev pass, 22.9 s CPU: matching 28% (`bestNear` 20%), trial encode 25% (v1 DEFLATE 1.4 s, residual 1.2 s, demote 1.5 s),
  index builds 22%, solve 11%. Feature extraction is 1.8%: Finesse-style features are not the bottleneck.
- Lifecycle: trials are 40% of background CPU. Pair accounting found 0 re-trials across 29 slices, so trial work is fresh;
  caching more cannot remove it.

## Native changes
- **Lean frame payload (changes quality).** When a frame has a residual program, `xdFramePayload` no longer DEFLATEs the plain
  version-1 program. The residual program carries the same literals and copies plus residual copies, and won 96% of the
  contested frames (`raw/frames-dev.txt`). Only the in-memory envelope encoder is lean; ZW3 windowed segments keep the full
  search. `xdEncOpts.full` keeps the old search as the test reference.
- **Encoder-supplied trial layouts (exact).** `xdEncodeOpsPol` hands each frame's decoded copies to `xdEncOpts.lay`, so
  `deltaOpt` lays a trial out without inflating and parsing the envelope it just wrote. Primed (dictionary) frames are still
  decoded. `code/laycheck.diff` compared both on every trial frame: 0 mismatches in 38,103 frames and 11.7M copies
  (`raw/laycheck.txt`); the final candidate repeats it on dev with the same outcome hash.
- Producer identity regenerated: the `'O'`/`'P'` digests change, so cached options from the old encoder are rejected.

## Results (`raw/ab-*.txt`, `raw/plan-regret.txt`)
| set | CPU base → cand | encode s | applied bytes | store | plan objective |
|---|---|---|---|---|---|
| dev cold | 21.75 → 20.29 s (−6.7%) | −16% | +0.02% | −0.11% (plan cache) | +0.001% |
| holdout cold | 46.69 → 44.16 s (−5.4%) | −15% | +0.06% | −0.14% (plan cache) | −0.001% |
| holdout2 cold | 70.11 → 66.76 s (−4.8%) | −15% | +0.09% | +0.02% | +0.006% |
| DF20 dev lifecycle | bg 118.2 → 112.9 s (−4.4%) | | | final store equal; cache −0.13% | |
| DF20 holdout lifecycle | bg 66.5 → 62.8 s (−5.6%) | | | final store equal; cache −1.0% | |

- **Noise.** The base A/A spread on dev is ±2%. Encode seconds come from rep 2 only, because rep 1 overlapped my test runs. Plan forms (deltas, local deltas, pins, CDC) are identical on all three families.
- **Base coverage.** Encode and option counts are unchanged, so discovery shortlists and trial sets are untouched: no good base is missed.
- **RSS and passes.** RSS is within noise; lifecycle peak allocation is 0.1–0.7% lower. Warm passes still re-plan with 0 encodes.

## Rejected or deferred (`code/screens.diff`, `code/screen_*.py`)
- **Pruning trials by bytes or direction.** The selected job ranks first by bytes in 33 of 145 nodes; older bases win 66 times.
- **Raw-length resid/demote predictor.** Regret is +0.46 to +0.69% at every band.
- **Other screens.** A frame-payload memo would cover 2.2% of program bytes. A per-index presence filter was neutral end
  to end. A radix-order index build cannot keep drop and probe order.
- **Literature.** Ddelta's sampled anchors with byte-wise extension mean sampled target probing, which changes quality
  (`IDEAS.md`). Shilane's and LoopDelta's locality is already served by the verify shortlist. Odess was not openly available.
  perf-book chapters 2 and 13 set the interleaved A/A method and the Amdahl ranking of targets.

## Tests
TESTS_PLACEHOLDER

## DF80 interaction
Trial layouts never read through the remote path; they come from in-memory encoder output. Base loads and the `authProveContext`
proof decode still read through pack access, unchanged. Cached layouts (`'L'`) are unchanged.
