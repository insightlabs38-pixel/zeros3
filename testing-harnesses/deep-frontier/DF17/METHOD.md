# DF17 method, audit and completion

## Planner audit (A)

I traced a candidate through the global optimizer (`AuthorityOptimize`):
discovery, option encoding, `rgEval` closure accounting, joint-placement
pack projection, search, `apply`, archive finalization (GC, full repack,
compaction), lifecycle, pruning and replanning.

| Cost | Where the planner has it | Finding |
| --- | --- | --- |
| Payload, envelope, record files | `cphys`, `meta`, `roundMeta` | Exact at pack price; 229/277 archived lanes within 0.5% |
| Pack rounding and headers | `projectedPackBytes` (joint placement) | Exact on large stores; on stores <300 KB it over-predicts 9–21 KiB because it models small loose batches as deferred (migration weight 0.1) while the harness finalizer packs them (`PackSmall`, weight 0) — 8 one-block lane-order flips, all here |
| Shared content, dictionaries, bases | `ref` counts, closure `require` | Counted once; DF16 dictionary ranges priced as base reads |
| Non-pack files (namespace, manifests, journal) | not modeled | 24–53 KiB per store, spread across lanes ≤16 KiB (median 0): decision-neutral, fitted offset holds out (median error 0.24%) |
| Dependency retention after prune | **missing before DF17** | Survivors pinned superseded bases: MDN pruned +31% vs CDC; now `survivor_bytes`, median error 0.18–0.32% |
| Read work | `rgModel` (B6 fit) | Ranks cold isolated reads (Spearman 0.851, 146 lanes) but measured/modeled = 1.80; warm reads are cache-dominated (0.27×, ρ 0.64) |
| Transition writes | `o.write` × MigrationWeight | Device writes 7.49× planned (median; p10 4.7, p90 42, ρ 0.88): loose staging and the finalizer's 100%-live repack are unpriced |
| Replanning, compaction after prune | not modeled | 5–27 MB per replan of a pinned survivor (held-out) |
| Planner CPU, memory | not modeled | Reported per run; memo removes repeated read pricing |

Calibration rows come from `calibrate.py`: 22 archived logs, hashed in
`raw/calibration.tsv.inputs`. The report comes from `calib_report.py`, and the
held-out-family offset is fitted on the other 54 families.

## Survivor horizon (B)

`markSurvivors` decides which contents survive a prune. Every key's newest
version survives. With `SurvivorKeep = k`, only the newest *k* contents of each
family survive. A family is the set of contents under one bucket and key prefix
that are linked through candidate bases. Contents with no links form one
family per prefix. Candidate links alone merged the m4 and grep histories
through shared gnulib, giving 7 survivors for 8 families
(`raw/frontier-store-candidate-families.log.gz`). A prefix alone would merge
unrelated releases kept in one directory.

`rgEval.surv` is a shadow evaluation whose permanent requirements are the
survivors. It mirrors every move incrementally and adds
`SurvivorWeight × closure bytes` to the objective. The `forbid` ablation keeps
survivors CDC, which is the production `newest` rule applied to this
survivor set. Tests:

- `TestDF17SurvivorShadow`: the incremental closure equals a from-scratch
  closure over 400 random moves, and the oracle bounds the search.
- `TestDF17SurvivorFamilies`: the family rule.
- `TestDF17DefaultPlanUnchanged`: weight 0 leaves the plan unchanged, and
  versioned keys stay CDC under `newest`.

Exact references come from the existing exhaustive `oracle`, with a 2²⁰
selection budget per partition. `heuristic` is the joint search without its
exhaustive pass over small partitions. `local` is the B5-style independent
per-object planner. Regret is measured on the full objective (storage,
reads, writes, survivor). "Chain", "family" and "retained set" coincide on a
single-history store (one partition under joint placement). The store lane
puts 7–8 families in one store to measure the retained-set level. Those
instances exceed the exact budget and are reported as unsolved, not as
failures.

## Pareto and workloads (C)

The frontier sweeps read weight {0, 2, 20, 400} (archive, research default,
mixed, hot) against survivor weight {0, 0.1, 0.25, 0.5, 1, 2, 4}. It does this
with and without joint placement, using predicted visible allocation,
survivor closure and modeled sparse read (`pareto.py`). Weights are explicit.
No scalar is reported as the result. Native lanes fix read weight 2.

## Planner execution (D)

CPU profile of the emoji-JSON sweep (`frontier-emoji.cpu`, 148 s): `touch`
took 98%. `wholeCost` took 70% and `sparseCost` 28%, re-pricing reads inside
the exhaustive passes. The read model of content *v* depends only on the
selected options of *v*'s base closure. `rgReadMemo` keys costs by that closure's
(node, option) sequence. It caps a closure at 64 contents and the map at
65,536 entries, is cleared on `apply`, and is exact. `TestDF17ReadMemoExact`
compares memoized and fresh costs after random moves, and the 42 sweep cells
are identical. What remains per single optimize is the first pricing of each
closure (whole reads over large COPY lists, for example 25 s on MDN). Merging
COPY ranges would change replay pricing, so it was not attempted without an
exactness argument.

## Runs and receipts

`raw/receipts.jsonl` holds every run. All were PASS, apart from one FAIL
caused by missing emoji DB fixtures (dev frontier, rerun). Development:
`frontier-dev3`, `frontier-store2`, `native-dev`, `native-dev-replan` and
`store-dev`. Confirmation: `conf-a`, `conf-a-replan`, `conf-a-store`,
`conf-a-frontier(-store)`, `conf-a2` (amendment) and `conf-b(-store)`.
Fetches: A recorded 27 objects, B reversed and matched 27/27. Derived SQLite
digests differ from DF16's because of the local SQLite 3.45.1 build.
Development emoji DBs were rebuilt the same way.

## Completion matrix

| Requirement | Status | Evidence |
| --- | --- | --- |
| A. Audit, missing and double-counted costs | Completed | Table above; no double count found; retention, writes and repack missing |
| A. Calibrated model with held-out families | Completed | 277 lanes, held-out-family offset, survivor predictions on 9 held-out families |
| B. Independent vs chain vs family vs retained set vs survivor | Completed | `local`, joint search, store lane, survivor weights; exact oracle on 420×2 small instances |
| B. Exact references, heuristic regret | Completed | Search = oracle; heuristic mean ≤0.31%, max 5.2%; store instances unsolved within 2²⁰ |
| B. Shared bases pin old content / fanout | Completed | Survivor pins measured and predicted; cross-family store bases |
| C. Pareto frontier, explicit weights, sensitivity | Completed | 4 read × 7 survivor weights; dominance tables |
| D. Profile, eliminate duplicated work, bounded memo | Completed | Closure memo, exact, capped; 17× on sweeps, 18–26% per optimize |
| Native: visible, snapshot, pruned, replanned allocation | Completed | Dev 10 families + store; held-out 9 families + store, A and B |
| Native: signed 4 KiB, 64 KiB, whole; cold and warm p50/p95/p99 | Completed | `DF8_SIGNED(_COLD)`; pruned state on A repeat and B (amendment) |
| Physical bytes read, dictionary/base bytes | Completed | `DF16_READWORK`, `signed_pack*` fields in logs |
| Encode/optimize CPU, peak RSS/heap | Completed | DF3OPT, DF17_LANE, receipts |
| Staging and compaction writes | Completed | DF3OPT `io`, replan and store write bytes |
| Dependency depth, retained bytes after deletes | Completed | Planned `max_depth`, `survivor_pinned`, pruned allocation |
| Frozen held-out confirmation | Completed | R1–R3, R5, R6 PASS; R4 NOT RUN on A run 1, PASS on A repeat and B |
| Model checkpoints, compressed, DB, executables | Completed as controls | Pythia, sed/grep xz, caniuse/emoji DB, libcurl/SQLite/BusyBox: no plan change |

Not attempted: pricing staging and repack writes in the planner,
re-fitting `rgModel` to this host, and a store-scale exact method
(MILP or decomposition). Each is bounded by the evidence above.

## References

- W. F. Tichy, "RCS — a system for version control", SPE 1985. The newest
  revision is stored whole and older ones as reverse deltas. This is the
  `newest`/`forbid` rule.
- Git `Documentation/technical/pack-heuristics.txt` and `pack-objects`
  delta window. Recency-ordered bases keep recent objects cheap to read.
- S. Bhattacherjee et al., "Principles of Dataset Versioning: Exploring the
  Recreation/Storage Tradeoff", PVLDB 8(12), 2015. The paper covers
  storage/recreation trade-offs over version graphs, NP-hardness of the
  constrained variants, and spanning-arborescence heuristics. The existing
  `edmonds` start and the oracle-regret method follow it.
- J. Edmonds, "Optimum branchings", J. Res. NBS 71B, 1967.
- R. C. Burns and D. D. E. Long, "Efficient distributed backup with delta
  compression", IOPADS 1997. Version jumping bounds chains by periodic full
  versions, an alternative to pricing survivors.

These shaped the comparison lanes. None was adopted without measurement
against ZeroS3's retention and placement.
