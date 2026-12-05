# DF41 frozen confirmation (written before the h41 holdout is fetched)

## Hypothesis and variant
- **H.** On the current engine the incremental-state lock-in is a stale constraint, not search regret: a pruned or
  deleted version's record that collection has not yet removed names a retained content as a base, the slice keeps
  that content shallow, and nothing re-plans the family once the record is collected. Pricing a released start in
  the optimizer and making the family due again after collection removes the lock-in at small CPU cost.
- **Variant `cand`** = incumbent + three changes in `zeros3.go`: `rgBuild` records outside records per node
  (`extBy`); `releaseGaps`/`releasedSearch` price the released start for constrained partitions (same candidates,
  same physical inventory and transition writes, outside depths lifted on a separate evaluation, reported as
  `OptimizeReport.blocked` when the plan changes and gains at least `MinGain`); the DF27 scheduler remembers those
  records (`optSched.block`), and after each maintenance pass makes the families of the collected ones due
  (`release`); a history prune that removed versions notes the pruned keys. Parameters: none new (MinGain 0.01,
  serve policy, family table bound 1024). Candidate engine sha256 `324cd17f...` (the commit that adds this file).
- **Incumbent `base`** = DF40 close `71441eeb` (engine sha256 `c33bf091...`).

## Cohorts (h41, fetched by `code/fetch_df41.py OUT h41` after this file is pushed)
- Versioned: `rsp-node` (@rspack/binding-linux-x64-gnu 2.3.0-2.3.3, one key, ~50 MB, windowed ZW3 path),
  `esw-wasm` (esbuild-wasm 0.27.2-0.28.0, binary), `sass-js` (sass.dart.js 1.106.0-1.108.1, text; rollback family),
  `mdi-json` (@iconify-json/mdi icons.json 1.1.67-1.2.3; alias family with an identical re-PUT and a delete).
- Collection `npmC` (13 unrelated packages in bursts), controls `rnd` (16 x 1 MiB random, unrelated overwrites),
  `small` (256 x 4 KiB), seed 4101. A version the registry lacks is skipped and logged (no substitution).
- Schedules (`code/make_trace.py ... h41`, 8 epochs, seed 4102): `trace` = ordinary PUT/DELETE plus an API
  keep-last-2 prune of every versioned family at the end of each epoch from epoch 3 (before the epoch's slice);
  `native` = the maintenance runner's keep-last 2 for every key (trace prunes ignored).
- Lanes (`code/ab_h41.sh`, native DF27 runner on a virtual clock, settle 1 epoch, max delay 3, work 256 MiB,
  one maintenance pass per epoch, 4 drain epochs): per-family `trace` lanes for the four versioned families (each in
  its own store), whole-store `trace` and whole-store `native`. 2 repetitions, arms interleaved (order alternates).

## Measurements
Final modeled retained bytes of the incumbent plan (`TestDF41Diag`), the plan after `gc -apply` (released optimum
reference), allocation after the CDC-only drain (`gc, repack -recompress, compact, gc`, st_blocks without caches; hot
and after cold rebalance), plan-cache bytes, lane process CPU (user+sys) and peak RSS, slices, `verify -deep`, and a
read of every current and retained version by SHA-256 (`TestF19Read`).

## Acceptance rules (all must hold for DF41_EFFECTIVE)
1. **Exactness.** Every lane of both arms: `verify -deep` OK; reads 0 mismatches, 0 read errors; state errors equal
   between arms.
2. **Escape.** Per-family lanes: wherever `base` ends with incumbent bytes above its collected plan by more than 1%,
   `cand` ends within 0.5% of its own collected plan. No per-family lane of `cand` ends with more modeled bytes than
   `base` (+0.5%). If no family locks in under `base`, rule 2 is recorded as NOT EXERCISED (mechanism unconfirmed).
3. **No byte regression.** Whole-store lanes: `cand` drained hot allocation <= `base` x 1.005 (mean of repetitions).
4. **CPU.** Whole-store lanes: `cand` lane CPU / `base` <= 1.10 (mean of repetitions). Per-family lanes: CPU is
   reported absolutely; for families that do not lock in under `base`, `cand` / `base` <= 1.15.
5. **Memory.** Lane peak RSS `cand` / `base`: geomean <= 1.05, worst lane <= 1.15.
6. **Gates.** Focused tests, fast lane, strict root-qualify, both strict authority selections and G1 pass on the
   final identity.
Run-to-run CPU noise on this 4 vCPU host was up to 10% in screening; rules 4-5 compare means of interleaved runs.
No rule may be changed after the fetch; a failed rule is reported as such.
