# MA57: Exact incremental optimizer evaluation

**Verdict: EFFECTIVE.** Closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, lines 89,563–90,392. Reviewed candidate storage bookkeeping, survivor and report shadows, incremental invalidation, pack projections and sparse/whole read costs. Adjacent solver, preparation and report call sites are interfaces, not extra coverage.

## Correctness
An accepted negative whole-read weight disables whole-cost computation on fresh and in-pass paths, but the persisted-hit branch still copied the previously priced value into the inactive accumulator. On the independent CLI lane, the same store/config reported a local objective of 796,264.706 cold versus 772,358.312 warm after positive priming. The five chosen changes were identical in that lane. The isolated fix restores inactive-model behavior while preserving positive and zero controls, 56 cached reads and exact normalized plan parity. No valid cached cost or persistent format is removed.

## Measured mechanisms

Five matched stock/selected pairs. Timing and allocations below are per operation.

| Workload | Stock → selected, median time | Stock → selected, allocated/op |
| --- | ---: | ---: |
| 65,536-node survivor evaluator construction | 14.78 → 13.48 ms | 12.38 → 7.41 MB |
| Leaf invalidation | 20.22 → 9.56 ns | 0 → 0 B |
| Narrow invalidation | 159.30 → 65.79 ns | 32 → 0 B |
| 1,024-dependent invalidation | 75.59 → 5.72 µs | 42,152 → 0 B |
| 12,000-dependent invalidation | 801.67 → 67.10 µs | 353,544 → 23 B |
| Sparse model, 1,024 components | 6.40 → 6.57 µs | 448 → 0 B |
| Whole model, 96 components | 13.16 → 4.28 µs | 6,752 → 0 B |
| Whole model, 1,024 components | 234.03 → 183.74 µs | 112,320 → 112,320 B |
| Warm authority optimizer, real modeled history | 283.33 → 282.65 ms | 225.24 → 223.69 MB |

The real warm optimizer's time was essentially unchanged (matched ratios 0.93–1.05). It used 414,089 versus 455,470 allocations per pass, but the bytes reduction was modest relative to the whole planner. The large whole-model lane intentionally uses the incumbent transient path; do not interpret noisy timing on that unchanged allocation path as a speedup. Epoch tags are admitted lazily (only after 16 distinct visits); the reused DFS stack has an evaluator-private retention cap.

## Independent placement experiment
A [separate prototype](patches/layout.patch) maintains digest-order membership with a rank bitmap. It matched 640 isolated pack projections and 420 transitions in the actual evaluator, including the occupancy threshold. On 131,072 constructed components it delivered 232 → 6.55 µs at 1% active and 241 → 53.6 µs at 10%; 75% was slower (323 → 345 µs) even with the dense projection fallback. The real small native placement fixture had 26–29 of 56 components active across 25 trials, outside admission. The retained index costs 4 bytes per component globally, plus a bit per evaluator component and sparse scratch. **Not in the selected bundle; no demonstrated large native plan improvement or storage change.**

## Qualification and reuse
- Exact receipts: 1,080 accounting moves, 60 shared/cyclic invalidation graphs, an epoch wrap across 257 nodes, 13 probe sizes, and mixed sparse/whole scratch including retention-bound cases.
- Real baseline, survivor and joint-placement optimizer plans match across close/reopen; independent negative, zero and positive whole-weight controls verify exact cache semantics. Both the [isolated patch](patches/selected.patch) and [prior-patch composition](patches/composed.patch) preserve unchanged plan choices and receive focused tests, race where composed, standalone and CLI checks. See [reproduction](REPRODUCE.md) and [next coverage](NEXT.md).
