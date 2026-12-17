# DF95 · Global representation solver and closure optimization

**Baseline:** research/next 2cb714ae (DF94_COMPLETE). Host: 4 vCPU, Go 1.27.0. Families: DF53 dev (25 objects), held-out
holdout (339) and holdout2 (65). Policy: the serving default (mixed profile, so read and whole-read weights are both
on; MaxEvals 400k). The lab is `code/zeros3_df95lab_test.go.txt` (tag `df95lab`; the read lab also needs the B6 tags).
It replays AuthorityOptimize's planning phases on the real graph. `code/ab.sh` runs the end-to-end A/B.

## Cost map (raw/profile-solve-dev.txt, raw/solve-base-holdouts.txt, raw/trace-*.txt)
- **Solve share.** Solve (current, local, global, release gaps) is 2.0 / 3.0 / 5.5 CPU-s of 17 / 40 / 59 s cold
  passes (8–12%).
- **Where solve time goes.** 96% of it is read pricing: `touch` recursion on read-memo misses.
  - The misses are 10.5k / 21k / 30k closures, against 234k / 517k / 1.08M hits.
  - Each miss runs 12 probes plus one whole read. Sparse probes are 63% of the pricing, whole reads 32%.
- **Inside `touch`.**
  - Map insertion and hashing for the touch set: 41%.
  - `slices.BinarySearchFunc` over units and COPYs, with a closure call per probe: 28%.
- **Graph shape.**
  - Largest partitions: 38, 262 and 192 nodes; up to 19 options per node; 209–643 multi-base options.
  - Every large partition is connected by base candidates alone. Shared components never join base-only regions
    (raw/partitions.txt: 0 cross-region components).
- **Search phases.**
  - cascade and lift are 54% of evaluation time on dev, single moves 46%.
  - The arborescence, current and single-base restricted starts each win some partitions (trace), so none is redundant.

## Retained (exact: identical selections, objectives and outcome digests on all families)
1. **Dense, generation-stamped touch set.** `rgTouch` indexes components and node body records in arrays stamped
   per read. Reset is O(1). Features iterate the touched keys; the sums are integers, so order cannot matter. Solve
   −20%.
2. **Inline table searches.** `rgFirstUnit` and `rgFirstCopy` write out the lower-bound loop. The probe sequence is
   identical to `slices.BinarySearchFunc`, so results match even on unsorted input. The dictionary search is skipped
   for options without primed frames. Solve −52% in total.
3. Producer sum 'S' (settled partitions) regenerated, and the source map regenerated. There is no format change.

## Results (raw/ab1-c1c3.tsv: fresh processes, interleaved, 3 reps, medians; cold apply, then a warm pass)
| family | search s cold | warm pass CPU | warm search s | cold CPU | wall | RSS |
|---|---|---|---|---|---|---|
| dev | 2.06 → 1.03 (−50%) | 2.51 → 1.99 (−21%) | 0.94 → 0.48 | 17.2 → 16.3 (−5%) | −10% | −4% |
| holdout | 3.07 → 1.88 (−39%) | 5.32 → 4.67 (−12%) | 1.16 → 0.73 | 40.5 → 39.9 (−1.5%) | −5% | −1% |
| holdout2 | 4.98 → 3.01 (−40%) | 7.80 → 6.78 (−13%) | 2.34 → 1.39 | 59.5 → 58.1 (−2%) | −7% | +2% |

- Evaluations, planned objective and bytes are identical in every row.
- Cold-pass CPU varies 1–7% between same-arm runs, so the cold totals are within noise. The search and warm figures
  separate clearly.

## Measured negatives and audits
- **Whole-read span coalescing (DF84's idea)** (raw/coalesce-dev.txt, code/coalesce-spans.diff).
  - The implementation was exact.
  - Merging spans removes only 14% of the 34.6M requested spans: the encoder already joins adjacent copies. The spans
    also arrive out of base order, and the sort costs more than it saves: solve +30–60%. Rejected.
  - Integer replay accumulation is moot here: the serving policy has no replaying options, and replay pricing is
    unchanged.
- **Budget.** MaxEvals ×4 and ×16 changes no plan on any family (raw/budget.txt). The one partition that exhausts
  its budget (holdout2, 192 nodes) still reaches the same selection. No adaptive budget.
- **Optimality gap** (raw/gap-*.txt). An iterated local search (40 kicks per partition, each followed by the
  production local search) improves the objective by 0.65% / 0.08% / 0.28%. That takes roughly twice the solve's
  evaluations, and the gain falls mostly on a few 11–38-node partitions. Not adopted.
- **AND/OR branch-and-bound** (code/literature.md).
  - Shared-component and closure-scoped read terms put each delta family on one pseudo-tree branch, so the AND/OR space
    is no smaller than the OR space.
  - No admissible read lower bound is cheaper than pricing the read itself.
  - The existing partitions are the primal graph's components.
  - Not ported.
- **Selected-option pointer cache:** −2%, inside the noise (raw/selopt-holdout2.txt). Reverted.
- **projectedPackBytes vs the finalizer (opt-in joint placement)** (raw/joint.txt): packs are under-predicted by
  1.6 / 1.5 / 1.6% and record files over-predicted by 0.1 / 7 / 12%.
  - The bias is uniform across families. Decision effect not established; no change.
- **Read model vs cold reads** (raw/reads-summary.txt; 758 reads, page cache dropped).
  - Actual/model medians are 0.58–0.69: this host is faster than the B6 fit.
  - Rank correlation is 0.67–0.90 per mode, but weaker within delta depth classes.
  - Depth-2 sparse reads are under-priced relative to CDC on dev and over-priced on holdout. The signs disagree, so
    no reweighting from these two corpora.

## Tests
- `zeros3_df95_test.go`:
  - The pre-DF95 read model (map set, generic searches) as a verbatim reference over 1,500 random graphs. These cover
    cycles, multi-base, headers, primed dictionaries, restartable blocks, replay, structured, compiled CPU, canonical
    and splice options, and moves between reads. The test requires bit-identical sparse and whole prices and read
    features.
  - Generation wrap.
  - Search equivalence.
- 5 mutants (search bound, own stamp, mask reset, node count, unit bound) are all killed.
- Focused regression (DF95, DF17/24/27/28/32/41/43/45/53/54/79/81/84/88/94, DF3x, B6–B10, GF4, AuthWindowed): 180
  selected, 162 pass, 18 skip, 0 fail, both native (raw/regression-native.txt) and with ZEROS3_G1_RETIRE_ALL=1
  (raw/regression-retire-all.txt).

## Qualification (integrated DF95+DF96 tree dffa1404, each lane once; raw/integration-*)
- Combined affected regression, 272 tests (this selection plus DF96's): native 245 pass / 27 skip / 0 fail; retire-all 245/27/0.
- `scripts/validate.sh fast`: PASS (2005 pass / 292 skip / 0 fail).
- `scripts/validate.sh authority`: native 109/11/0, retire-all 2216/282/1. The one failure is TestDF92LooseInventoryConcurrentPublish,
  the load flake DF94 already recorded. In isolation: 0/40 on both trees. Under 6-way load: 83/480 integrated vs 85/480 baseline.
  Not worsened, not in scope, and the lane was not rerun.
