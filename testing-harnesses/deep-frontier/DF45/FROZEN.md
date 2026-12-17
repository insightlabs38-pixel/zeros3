# DF45 frozen confirmation (written before the holdout fetch)

**Incumbent / candidate.** Incumbent identity = executable SHA-256 (`ZEROS3_PLAN_CACHE_IDENTITY=exe`, the
DF24-DF44 rule, same binary) and DF28 refuse-when-full (`ZEROS3_PLAN_CACHE_EVICT=refuse`). Candidate = the
engine committed with this file (`zeros3.go` SHA-256 in LEDGER), producer identity + value admission.

**Hypotheses.** H1: a new executable whose plan-cache producers did not change reuses their entries (P above
all), with plans identical to cache-off. H2: a real producer change invalidates exactly the kinds whose closure
it touches. H3: under a budget below the working set, value admission keeps more regeneration value than
refuse-when-full at equal bytes.

**Holdout cohort (fresh: no earlier DF, F-audit or Dot cohort names these packages; repo grep 19:30Z).**
`code/fetch_df45.py holdout`: H45-quill (quill 2.0.0-2.0.3, largest dist .js), H45-gsap (gsap 3.12.2-3.12.5),
H45-mermaid (mermaid 11.0.0-11.3.0), H45-fa (@fortawesome/fontawesome-free 6.5.2 and 6.6.0, svgs/solid/*),
H45-rnd (3 MiB seeded random). Trace `make_trace.py`, schedule and binaries exactly as dev (`build_variants.sh`
on the frozen candidate; schedule `0-3:A,4-6:B,7-8:C,9-10:D,11:A,12-13:A2`). If a package or version cannot be
fetched, the family is dropped and recorded; no substitute after the fetch.

**Lanes and repetitions.** Phase 1: prod, exe, off, interleaved, 3 reps. Then M = max(1, floor(0.6 x rep-1
prod final plan-cache MiB)); phase 2: val<M>, ref<M>, interleaved, 3 reps. Statistic: per-epoch median over
reps; sums are sums of medians. No lane overlaps other CPU work.

**Rules (all must hold).**
| ID | Rule |
|---|---|
| R1 | Exactness: at every epoch the plan digest is identical in every lane and rep; every lane ends with `verify -deep` rc 0, missing 0, corrupt 0 |
| R2 | Compatible upgrades (epochs 7 unrelated code, 12 same-source rebuild): sum prod <= 0.45 x sum exe (dev 0.17-0.21) |
| R3 | Doc-only upgrade with arrivals (epoch 4): prod <= 1.20 x exe (dev 0.89-1.09; one epoch, +-15% noise) |
| R4 | Invalidation: prod P hits = 0 and P misses > 0 at epoch 9 (producer change) in every rep; prod P misses = 0 at epochs 7 and 12 in every rep |
| R5 | Whole timeline: sum prod <= 0.90 x sum exe (dev 0.68-0.79) and sum prod <= sum off |
| R6 | No first-pass cost: epochs 0-3 (same binary in every lane) sum prod <= 1.30 x sum exe (dev 0.85-1.14) |
| R7 | Budget: sum val<M> <= 0.85 x sum ref<M> (dev 0.70 at 1 MiB); peak plan-cache bytes of val<M> <= M MiB |
| R8 | No added retention: prod final plan-cache bytes <= 1.10 x exe final (dev 1.01) |

Verdict mapping: R1 or R4 failing is a correctness failure (blocks EFFECTIVE, investigated before closure).
Rules are not amended after the fetch; post-holdout work is labeled.
