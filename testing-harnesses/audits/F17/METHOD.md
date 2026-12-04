# F17 method

All engine measurements run the real engine at **89cf2f4** in a detached worktree, through build-tagged test files
in `code/` (copied next to `zeros3.go`). Research hooks live in `patches/F17-research-pinfree.patch`; default
behaviour of the patched engine equals the base engine except the plan-cache key (one extra field). Every store is
read back and compared with its source SHA-256 after each mutation step.

## Track A: which records share which compression context (dictionary facility location)

**Decision.** A cold pack holds its records LZRC-coded in 64 KiB restartable blocks, each block primed by a
32 KiB dictionary. Today the pack trains one dictionary from <= 64 sampled records and every record names it. The
record header already carries the dictionary's SHA-256 and the reader (`dictFor`, `fileDictFunc`) resolves any
dictionary record of the same pack, so the assignment is free to vary per record with no format change.

**Formulation (uncapacitated facility location).** Records i (a family's distinct CDC chunks in SHA-256 order,
the order tier rebalance packs them; a family stands for one 64 MiB cold pack), candidate dictionaries j:

    min  sum_j open_j y_j + sum_ij c_ij x_ij   s.t.  sum_j x_ij = 1,  x_ij <= y_j,  y binary,  [sum_j y_j <= M]

`c_ij` is the exact stored size of record i coded by the engine's LZRC coder in 64 KiB blocks primed by j (block
table included, the engine's raw-fallback rule applied); `open_j` is both stored copies of j's LZRC stream plus
record framing (the engine writes stream and "ZSND"+stream). "none" has open cost 0. Candidates: none, the engine's
sampled dictionary, one COVER dictionary over the pack, COVER per extension group, and sketch k-means clusters
(k = 2, 4, 8, 16) refined by two codec-space Lloyd rounds (reassign each record by the coded size of its first
64 KiB, retrain). `code/zeros3_f17_ctx_test.go` mode `matrix` writes the full matrix.

**Solvers (`code/ufl.py`).** Single-dictionary baselines; extension rule; `km<k>` (each record to its cheapest
dictionary of the last Lloyd round, or none); greedy add; greedy + add/drop/swap local search (with and without
M); **exact optimum by HiGHS MILP** (strong formulation, mip_rel_gap 0) with and without M. The MILP is exact over
the candidate set only; optimality over all possible dictionaries is not claimed anywhere.

**Independent evaluator.** Mode `eval` reads each solver's assignment, recodes every record with its dictionary,
decodes every block with the engine decoder, compares bytes, and re-sums records + dictionary streams + framing.

**Real cold packs (engine).** `patches/F17-X-multidict-cold-research.patch` lets `tier rebalance` take an offline plan
(`ZEROS3_F17_COLDPLAN`: chunk SHA -> dictionary SHA or none; `ZEROS3_F17_COLDDICTS`: the dictionaries). It stages each
planned dictionary like the engine's own (both copies), codes each record with its planned one, and leaves everything
else (block size, raw fallback, framing, index) to the engine. Lanes per family: base 89cf2f4 writer, and the research
writer with the plans of none, engine, cover, km16, milp, milp-M4. Each lane: PUT the family into a fresh store, `tier
policy cold`, `tier rebalance -apply`, then the unmodified 89cf2f4 binary runs `verify -deep`; cold pack bytes are the
`tiers/cold/packs/*.pack` sizes (`code/run_cold_md.sh`, `code/run_cold_all.sh`; mode `plan` writes the plan TSV).

**Cheap rules (post-holdout exploratory).** Mode `sketch` re-runs the sketch k-means and writes each record's cluster
dictionary (no trial encode); `code/cheap_rules.py` adds COVER and none fallbacks. `code/sampled_open.py`: greedy +
local search on a seeded 2/5/10/20% record sample (open costs scaled by the fraction), then every record takes the
cheapest opened dictionary; model totals from the full matrix, 5 seeds; candidates are still the whole-pack ones.
`code/encode_free_candidates.py` keeps only candidates whose training codes no record (none, engine sampler, COVER,
COVER per extension group, COVER per sketch cluster before any codec-space round) and repeats the full solve and the
5/10% sampled opening on that restricted matrix. Sample-trained candidates: `F17_TRAIN_FRAC=0.1` trains every candidate
(sampler, COVER, groups, sketch k-means and its rounds) on a seeded 10% record sample while the matrix still prices
every record; `sampled_open.py` then opens on that training sample (in-sample, overfits) and on a disjoint validation
sample of the same size (5 seeds). Share of the exact gain = (COVER - rule) / (COVER - exact), COVER and exact from the
whole-pack candidates (`code/cheap_summary.py`).

**Root suite.** 89cf2f4 + both engine patches (default off): the root module's test binary (`go test -c`, go1.27.0,
standard library), every top-level test, fuzz seed and example split round-robin into 2 sequential processes
(`code/run_root_suite.sh`). The testing-harnesses t1run runner was not used (it fetches the toolchain its go.mod lists).

## Track B: dependency lifetime (stranded bases)

`code/zeros3_f17_life_test.go` drives a real store: PUT a family, reclaim, `AuthorityOptimize` with the CLI-default
policy (order newest, depth 2, <= 2 bases, min saving 0.10, 4 candidates, region discovery, locality 0/32/256, 2
workers, apply), reclaim, then a lifecycle step (delete units, prune history, reclaim), verify every survivor,
optimize again, and finally optimize the **survivors alone in a fresh store** (the clairvoyant control: the layout
one would have chosen knowing the deletion). Allocation is `du`-style block allocation per top-level directory.
Plan cache off in every lane (`ZEROS3_PLAN_CACHE=off`, matched A/B; a research hook disables it anyway).
`F17L_ORACLE=1` also reports the engine's own exact per-partition oracle (`g.solve("oracle")`, product of option
counts <= 2^20; partitions above that are not exact and are counted in `oracle_parts`).

**Research start (pin-free).** After the normal search of a partition that contains a non-live node, an extra
start: restore the saved options, build the arborescence with every option that bases on a non-live node removed
and non-live roots priced 0, re-hang every node still on a non-live base to its cheapest depth-feasible option,
local search (MaxEvals/4), keep it only if the objective is lower. Switch: policy field or `ZEROS3_F17_PINFREE=1`.

**Stranding screen** (`code/strand_screen.py`, post-holdout exploratory): for each version family (each release
its own object), deletion masks, the units scenario above, base and research start. Every proper subset for ts-js (4
releases) and H17-ver (6); jq-ver (8): oldest-k, newest-k and 12 seeded random masks (full enumeration was stopped
after 6 masks at about 35 s per mask pair; those 6 are kept; 30 distinct masks in all); vue-roll (16): 8 seeded random
masks, time-boxed to 02:30Z: 4 complete, 1 without its fresh control (left out of the summary), 3 not run. jq-roll
was dropped: Track C covers oldest-first deletion on the same jQuery series. `code/strand_summary.py` counts a plan
above the oracle only where the oracle is exact; "fresh" is the engine's own from-scratch layout of the survivors, a
control and not a lower bound (the research start beat it on 2 vue subsets).

## Track C: rolling retention, online vs clairvoyant

Scenario `rolling`: releases arrive oldest first as separate objects; after each arrival the store keeps the newest
W (delete, prune, reclaim) and optimizes eagerly; per epoch the same window is also put into a fresh store and
optimized (clairvoyant layout of that window). Sums over epochs of allocation, planned objective and written bytes.
Lanes: base, research start, `Algorithm=oracle` (exact per partition). DF27's lifecycle test (eager vs bounded
scheduler) re-run on caniuse-json, the only DF27 family reachable from this host.

## Holdout
Selection frozen before any holdout fetch; acceptance rules frozen before the holdout fetch; deviations recorded
before measurement (HOLDOUT.md). Track A holdout families larger than 64 MiB of distinct chunks use every 2nd file.

## Not measured
Remote request counts and latency for multi-dictionary packs; CPU of a production multi-dictionary writer (only the
offline matrix and the research writer's rebalance time); cache residency and cross-tier placement; the
plan cache's value (F10/F12 cover it); scheduler path dependence beyond caniuse-json (GNU ftp unreachable, 403).
