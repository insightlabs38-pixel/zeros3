# MA62: Scoped snapshots and report accounting

**Verdict: EFFECTIVE.** Tested closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43` lines 93,018–93,686. The core patch removes whole-graph copies during partition search and corrects a diagnostic pin undercount. It does not change planning policy, data formats or engine defaults on this branch.

## Selection and memory

Cumulative MB allocated per solve, not peak RSS. Prepared graph timings exclude fixture generation.

| Case | Stock → scoped MB | Paired wall-time ratio (range) |
|---|---:|---:|
| Isolated local/8192 | 269 → 0.871 | 0.02 (0.02–0.03) |
| Isolated global/2048 | 84.9 → 17.8 | 0.40 (0.34–0.43) |
| Isolated global/8192 | 1.35e+03 → 272 | 0.27 (0.23–0.28) |
| text-wide local | 0.264 → 0.0673 | 0.87 (0.83–1.80) |
| text-wide global | 4.34 → 3.56 | 1.02 (0.66–1.60) |
| ladder-wide local | 0.435 → 0.0906 | 0.58 (0.53–0.77) |
| ladder-wide global | 6.3 → 4.92 | 1.05 (0.89–1.22) |
| group-true local | 1.24 → 0.0579 | 0.31 (0.29–0.32) |
| group-true global | 6.2 → 1.47 | 0.68 (0.56–0.74) |

The local stress lane is deliberately a many-small-partition control. Independent MA61 oracle storage is still quadratic on that global shape; layering its oracle-compact patch reduced global/8,192 allocation all the way to 3.95 MB, with exact synthetic choices and evaluator transitions. Neither that compound speedup nor the best single native case is a whole-optimizer estimate.

## Diagnostic correction and alternate experiments

- **Native pin undercount:** on a real scoped CDC alternate with an outside dependent at depth 2, stock charged 4,096 metadata bytes but showed 1 pin where 2 were required. The correction restores the missing pin and removes the corresponding CDC count. The baseline fails the targeted assertion; ordinary req=1 CDC and excluded req=0 nodes stay correctly classified. Logical bytes and chosen plans do not change.
- **Report probe work:** removing the second feature walk left every tested report field unchanged; native kernels were not a uniform improvement (paired time ratios text-wide: 0.89 (0.85–1.06), ladder-wide: 0.97 (0.61–1.32), group-true: 0.68 (0.66–0.70)). Keep it as a separate prototype. Touch-scratch reuse had little effect on ordinary small touches and is not selected.
- **Settled signatures:** gated scratch preserved the canonical digest and exact key binding (changed outside refs and prices still miss; missing identities stay ineligible). Warm 512-node isolated signature allocation fell from 289.6 to 2.33 kB. A real settled cache lifecycle passed, but there is no isolated native optimizer speed claim. Preserve the gated patch independently.

## Qualification

Four native families produced 22 identical normalized plan/report rows; the 20 published records and byte-exact whole/range reads matched through reopen. Noncontiguous ordinal restore, report probes, numeric occupancy, cache lifecycle, archive interruption/reopen/fail-closed, focused race, vet and single-file build passed. No broad root suite or real media failure was claimed. All diffs reconstruct their exact tested source.

[Method and caveats](METHOD.md) · [Reproduction](REPRODUCE.md) · [Native receipts](raw/native-exact.txt) · [Native timing](raw/native-timing-pairs.tsv) · [Core patch](patches/selected.patch)
