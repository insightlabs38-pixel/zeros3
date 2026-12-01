# DF17 · Global representation economics and the unified storage planner

## Decision

The planner's visible-state cost model is accurate. What it got wrong was
**time**: it priced only the current retained set. The DF15/DF16 research
order (`oldest`) let a survivor stay a delta against a superseded base, so
after older releases retire the survivor pins that base. Production's
order (`newest`) removes this cost by always keeping the newest version
CDC. That forbids every survivor delta, even when the base also survives.
DF17 adds an opt-in **survivor horizon** that prices the post-prune closure
exactly (`SurvivorWeight`, `SurvivorKeep`) and adds **survivor bytes** to every
plan report. It also adds an exact, bounded read-cost memo that removes most
re-solve cost. Both passed the frozen held-out rules. The horizon stays
opt-in, and defaults are unchanged. [Protocol](FROZEN.md) · [Method](METHOD.md) ·
[Reproduce](REPRODUCE.md) · [Verdict](raw/confirmation-verdict-a2.txt)

## Evidence

**Cost model.** I used 277 archived DF8–DF16 lanes from 55 families. Predicted
pack allocation was within 0.5% for 229 of them. With an offset for non-pack
files fitted with each family held out, the whole-store error had a median of
0.24%. For lane pairs at least one block apart, the predicted order matched
the measured order in 282 of 290 pairs. All 8 flips were within one block.
The new survivor prediction matched measured pruned packs with a median error
of 0.18% (held-out, 40 lanes; max 3.8 KiB on a 28 KiB store). The read model
ranks cold reads well (ρ 0.85) but under-scales them by 1.8×. Device writes
are 7.5× (median) the modeled transition writes, because staging and the
finalizer's full repack are not priced.
[Calibration](raw/calibration-report.txt)

**Lifecycle, held-out (acquisition A, B reproduced 150/150 cells).** Each
row is visible / pruned-survivor allocation against `oldest`:

| Family | `forbid` | `w1` (primary) | Replan writes `oldest` → `w1` |
| --- | ---: | ---: | ---: |
| caniuse JSON | 0.0% / −10.9% | 0.0% / −10.9% | 5.4 → 0.5 MB |
| TypeScript JS | +3.2% / −3.8% | 0.0% / 0.0% | 11.7 → 11.7 MB |
| sed tar | −1.4% / −17.0% | −1.4% / −17.0% | 14.9 → 2.4 MB |
| gzip tar (new) | +2.7% / −8.1% | +2.7% / −8.1% | 8.7 → 1.5 MB |
| mime JSON (new) | 0.0% / −7.1% | 0.0% / −7.1% | 0.3 → 0.0 MB |
| **7-family store** | **+3.8% / +2.4%** | **+0.8% / −3.2%** | 27.1 → 7.3 MB |
| libcurl, caniuse DB, sed xz, Pythia | = | = | = |

In single histories, w1 makes the same choice as `forbid` or as `oldest`.
Production's rule already gets most of the single-family lifecycle benefit.
In a multi-family store, histories share content (gnulib in GNU tars), and
forbidding survivor deltas is **dominated**: it is worse than `oldest` in both
states. Pricing beats forbidding by 2.9% visible and 5.5% pruned. On
development data the store gap was larger: `forbid` was +21% visible and
+12.6% pruned against `oldest`, while w1 was +4.0% visible and −4.0% pruned.
`oldest` reaches a small survivor only after replanning, which writes
5–27 MB. Even then its survivor stays larger than w1's unreplanned one
(sed tar 2.50 vs 2.48 MB, gzip tar 1.51 vs 1.49 MB). Warm 4/64 KiB p50 stayed
within 1.36× of `oldest`. Pruned whole-object reads were 1.8–2.9× faster
(sed tar 41.9 → 19.3 ms), because the survivor is no longer a delta.

**Joint optimization.** Over 420 (read weight × survivor weight) grid points
on 19 families, the joint search matched the exact oracle every time. Without
its exhaustive small-partition pass, regret was mean 0.25–0.31% and max 5.2%.
The independent per-object planner had a median regret of 16–20% and a max of
184%. Store-level instances (21 and 26 contents, 236 options) exceed the
2²⁰-selection exact budget and were left unsolved. The store-level search
predicts 10% less visible allocation than the per-family plans, through
cross-family bases. Pareto analysis: plans differ by workload. MDN has four
non-dominated plans, from archive (1.48 MB, 3.39 ms) to hot (2.46 MB,
2.14 ms). The survivor weight moves the plan at 0.1–2 on 10 of 19 families.
[Dev frontier](raw/frontier-dev-report.txt) ·
[Held-out frontier](raw/frontier-conf-a-report.txt)

**Planner execution.** 98% of search CPU went to re-pricing reads for
dependency closures it had already priced. The closure memo produces the
same plans and objectives (42/42 cells, plus a randomized exactness test).
It cut a full weight sweep from 148 s to 8.5 s and re-solves from 5.3 s to
<1 ms. A single native optimize spent 18–26% less CPU where the plan was unchanged (MDN 40.7 → 30.0 s). SQLite .so, with 0.9 s of search, was +6%.
The memo is capped at 65,536 entries. With the survivor shadow, w1 optimizer CPU stayed within 0.87–1.17× of `oldest`, and heap stayed within the rule bound. The held-out store
peaked at 1.1 GiB RSS, driven by caniuse DB delta encoding, not search.

## Disposition and handoff

Integrated in `zeros3.go`, opt-in, defaults unchanged. The integrated parts
are the horizon (policy JSON `survivor_weight`, `survivor_keep`), survivor
reporting, and the read memo.

Qualification:

- Passed: the race subset, the affected suites (350 s), vet, and the
  standalone stdlib-only build.
- The [full suite](raw/qualification-full-summary.txt) found one DF17
  defect. `state()` indexed survivors past base nodes that `rgBuild` appends
  when a caller skips `markSurvivors` (tests only; `AuthorityOptimize` was
  unaffected). It is fixed, with a regression test.
- Six full-suite failures remain, and all six also fail on the pre-DF17
  baseline: journal kill recovery, two stale wire-kind tests, and three
  DF10/DF11 tests that need an absent libiconv fixture.
- Frozen R4 was **NOT RUN** on the first A run, because a DF9 read gate
  skipped DF17 lanes. It passed after the disclosed fix on the A repeat and
  on B.

Next steps:

1. Price staging and finalizer repack writes (7.5× gap).
2. Rescale the read model to this host (1.8×).
3. Use explicit retention metadata instead of prefix-and-link families.
4. Develop a store-scale exact or bounded method for cross-family plans.
