# F17 decisions, production gap and F18 handoff

Source 89cf2f4. Bytes are stored bytes from receipts in `raw/`; "dev" and "holdout" as in HOLDOUT.md. Nothing here
assigns implementation authority; dispositions are research recommendations.

## Decision table

| mechanism | actual benefit (measured) | complete costs | conditions | evidence level | alternatives | disposition |
|---|---|---|---|---|---|---|
| **Multi-dictionary cold packs**: each record coded with its best dictionary of several in one pack (exact UFL over candidates, offline plan) (F17-001) | Real cold packs vs 89cf2f4: jsonA -40.5%, npmA -13.8%, mixA -8.8%, binA -2.0%, H17-npm -7.3%. Part due to assignment alone (vs one COVER dictionary, F15-I001): dev -1.4% to -6.7%, holdout H17-npm -3.8%, H17-bin -4.2%, H17-json -24.8%, H17-mix -5.1% | Planning: 62-99 trial encodes of every record (matrix 33-678 s per family on 4 cores; base rebalance 1.7-20 s). Solver: greedy+local search equals the exact MILP within 0.5% in < 0.1 s. Storage: 2-14 dictionary records per pack (16-25 KB each, stored twice). Read: a cold sparse read may fetch one more dictionary record per distinct dictionary (not measured). | Cold tier; heterogeneous packs (JSON collections, package trees). Small on homogeneous binaries. | Real engine (research writer `patches/F17-X-multidict-cold-research.patch`), decode-verified evaluator, base-binary `verify -deep`; model = realized to the byte, real packs within 0.05% | One COVER dictionary (simplest; the best single candidate keeps 89% of the assignment gain on jsonA, 0-18% elsewhere); per-extension dictionaries (-0.3%); larger single dictionary (F15-I005) | **DEEPEN**: integrate only with a bounded-CPU writer rule (next row) |
| **Cheap assignment rules** (F17-002) | Frozen rule km16 failed holdout (A-H1: 0.976x COVER on H17-npm; A-H2: 1.058x and 1.016x the exact optimum on H17-json and H17-bin). Sketch-only (1 encode per record, best k per family): npmA -3.1%, jsonA -1.6%, binA -0.2% vs COVER; the best k differs by family. Sampled opening (choose dictionaries on 5-10% of records, then code each record with the opened ones): f=5%: mean 0.7-3.4% above exact (worst seed 5.7%) at 8-18 trial encodes per record, keeping 9-90% of the gain over COVER; f=10%: 0.6-2.5% at 12-24, 32-96% of the gain (post-holdout, exploratory, 8 families). Encode-free candidates (no record coded to train them): 67-100% of the gain with their full matrix (30-41 encodes per record); opened on a 5-10% sample, 69-93% where the gain is large (mixA, H17-json, H17-mix), 12-59% elsewhere, at 5.5-15.2 encodes. Candidates trained on a 10% record sample: 19-31% of the gain (dev npmA, jsonA) | Sampled opening: 3-10x fewer trial encodes than the full matrix, still 8-24 per record; candidates still trained on the whole pack (k-means rounds code every record once more) | Same | km16: frozen holdout; sketch and sampled opening: exploratory on existing matrices, candidates trained on the whole pack | Probe only the first 16 KiB of large records (F17-I011); sketch admission with a COVER fallback | **REJECT km16** (frozen rule failed) and sample-trained candidates; **DEEPEN** encode-free candidates + sampled opening + probe |
| **Dictionary count cap M** (Pareto knob; F17-001) | Share of the assignment gain kept: M=2 29-100%, M=4 62-100%, M=8 93-100% (dev and holdout solves) | Exact MILP with a cardinality row, up to 152 s; greedy-ls-M within 0.1% | Read-side cost of each extra dictionary not measured | Exact solves (model = realized) | Uncapped | **DEEPEN**: M=4 is a natural default if remote dictionary fetches cost |
| **Pin-free search start** for partitions holding a non-live node (F17-004) | Dev jq-ver: store 172,032 -> 155,648 B (fresh 147,456). Deletion screen (post-holdout): H17-ver allocation better in 3 of 62 subsets, worse in 0, plans above the exact oracle +1% 6 -> 0; jq-ver better in 3 of 30, worse in 1, 6 -> 5, still 10 of 30 subsets >= 1.05x fresh; vue-roll better in 2 of 4. Frozen holdout: changed no plan. Rolling: jquery 1.073 -> 1.052x clairvoyant, vue 1.082 -> 1.098x (worse) | One extra arborescence and MaxEvals/4 local search per affected partition; suites pass (start off and on) | Version families after deletions; rare in package stores | Real engine, frozen holdout (no effect), exploratory screen | Exact per-partition oracle (next row) | **HOLD** (mixed on rolling) |
| **Exact per-partition oracle** where a partition holds a non-live node (F17-I004) | Rolling jquery packs 1.013x clairvoyant (base 1.045x); allocation 1.045x its own clairvoyant (1.055x the base one) vs base 1.073x | Optimize CPU 8.6x (jquery) and 26x (vue) summed over epochs; heavy tail: in the deletion screen the same exhaustive per-partition solve (as the reporting oracle) took up to 552 s on jq-ver and 1,667 s on one vue-roll subset per optimize pass (median under 4 s) | Partitions with option product <= 2^20 | Real engine, dev2 | Pin-free start | **DEEPEN** with a CPU cap (only when a non-live node is present) |
| **Incumbency pricing knobs** (MigrationWeight, MinGain) | None on the rolling gap (jquery 1.070x vs 1.073x at near-zero; vue 1.095x vs 1.082x) | n/a | Rolling retention | Real engine, dev2 | n/a | **REJECT** as the cause of the online gap |
| **Unit-local base policy** (F17-007) | Negative: jq-ver 708,608 vs 196,608 B (no deltas possible); npmA already unit-local | n/a | Version mirrors | Real engine, dev | Pin-free start / oracle | **REJECT** |
| **Journal compaction on delete** (F17-006) | Journal is 41% of a store after deleting half the objects (1.41x fresh) | see F16-I012 | Deleting workloads | Real engine, holdout | F16-I012 segments | **TRANSFERRED** to F16-I012 |
| **One global joint MILP** over representation, codec, layout, lifetime | Not built: not tractable or falsifiable at engine scale; the measured interactions separate along pack (Track A) and partition (Track B) boundaries | n/a | n/a | Reasoned from the two exact sub-oracles | Per-pack UFL + per-partition exact oracle | **REJECT** as formulated |
| **DF27 bounded scheduler path dependence** (F17-008) | Not reproduced on caniuse-json (eager 1,069,056 vs bounded 1,064,960) | n/a | Only DF27 family reachable here | Real engine, 1 family | n/a | **HOLD** (insufficient families) |

## Sensitivity and scalability
- **Dictionary cap M** (exact solves, 8 families): M=2 keeps 29-100% of the assignment gain, M=4 62-100%, M=8 93-100%.
  A cap is the operator's knob if each extra dictionary costs a remote fetch.
- **Sample fraction for opening** (5 seeds, 8 families): 2% 0.7-8.3% above exact (mean), 5% 0.7-3.4%, 10% 0.6-2.5%,
  20% 0.4-1.1%; trial encodes per record 6-15, 8-18, 12-24, 19-34. Being close to the exact total is easy where the
  gain over COVER is small: the share of the gain kept at 5% is 9-90% (binA lowest, H17-json highest).
- **Incumbency knobs** (rolling): MigrationWeight and MinGain from near 0 to 1 move the online gap by at most 3.2 points
  (jQuery 1.073x default, 1.070x near 0, 1.051x at 1; vue 1.082x, 1.095x, 1.114x): no consistent direction.
- **Solve time**: exact MILP proven optimal in 0.3-23 s uncapped (up to 153 s with M=4) for 216-3,010 records x 62-99
  candidates; greedy + local search <= 0.15 s within 0.5%. The cost is pricing: records x candidates trial encodes
  (33-678 s per pack on 4 cores), linear in both.
- **Track B oracle**: exact while the option product per partition is <= 2^20; summed optimize CPU 8.6x (jQuery) and
  26x (vue) in rolling retention. Per pass the cost has a heavy tail (screen: median under 4 s, 5 of 30 jq-ver subsets
  above 60 s, up to 552 s; one vue-roll subset 1,667 s), so any integration needs an evaluation budget per partition.

## Honest gap to production

Multi-dictionary cold packs (the strongest result):
- The research writer takes an **offline plan** from a Python solver over a **full trial-encode matrix**. Production needs a
  single-file standard-library Go planner inside `tier rebalance`: candidate training without trial encodes (COVER per
  sketch cluster on the whole pack; training on a record sample lost most of the gain), sampled opening, per-record
  assignment, deterministic output, bounded CPU and memory per pack.
- The research patch forces serial staging and builds dictionaries before the batch; crash safety, cancellation and
  restart of a half-staged multi-dictionary batch are untested. No fuzz or crash tests.
- No format change: records already name their dictionary by digest; the unmodified 89cf2f4 binary `verify -deep`s every
  multi-dictionary store. Still to check: gc and repack keeping a dictionary record alive while any record names it, and
  `packDicts` (64 entries) holding 2-14 dictionaries per pack.
- Remote cold reads (range requests per sparse read, dictionary fetches, cache hit rate) were not measured.

Pin-free start / exact oracle: measured on 89cf2f4; DF30 changes the objective and write price, so recheck on DF30's close.

## F18 handoff: remaining large gaps and unusual ideas

1. **Bounded-CPU multi-dictionary writer** (F17-I001, I002, I011): the exact assignment is worth 3.8-25% of cold pack
   bytes over one COVER dictionary on heterogeneous packs; the open problem is a writer rule at a few trial encodes per
   record. Measure in-engine on held-out packs with remote cold reads.
2. **Composition with F15**: COVER selection (F15-I001), dictionary size (F15-I005) and assignment (F17-I001) act on
   the same 32 KiB context; their gains are not additive by assumption. One joint measurement is missing.
3. **Online retention gap** (F17-003, F17-005, I005, I006): eager optimization under rolling retention stays 5-8% above a
   clairvoyant layout; about half is non-pack bytes (F16 journal and metadata), the pack part is closed by the exact
   oracle at high CPU. Lifetime-aware hub choice and bounded recourse are untested.
4. **Family dictionary vs delta chain** (F17-I010): a version family could share a dictionary instead of a dependency
   chain, removing lifetime coupling altogether. Untested.
5. **Read-side cost of shared contexts** (F17-I008): record order by dictionary inside a pack; requests per sparse read.
6. Not studied by F17: cache residency, physical placement across tiers, remote latency. F17 measured three couplings
   (codec context x grouping, dependency x retention, scheduler x history); the rest of the principal question is open.
