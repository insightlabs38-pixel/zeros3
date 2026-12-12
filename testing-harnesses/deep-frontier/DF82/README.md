# DF82 · Authority-aware incremental reachability

**Baseline:** research/next 4074ce8c (DF80_DF81_INTEGRATED). 4 vCPU guest, Go 1.27.0, no PMU. Receipts in `raw/`, harness in `code/`.

## Cost map (20k small objects, every object served by a delta record against one of 64 shared base pins)
- Scheduled mark, DF48 memo (the graph refused any store with records): 390 ms CPU vs 10 ms for the DF49 graph on the same objects
  without records. 43% `authLoad` (every live record re-read and parsed every pass), 11% stats of live loose chunks, the rest maps and GC.
- Whole scheduled pass with the authority graph: `maintDeadFiles` walking `chunks/` and `manifests/` is 57%; the mark is 17%, half of it
  stats of loose record pieces (the DF48 loose-check contract), the other half the rotation slice (1/8 of manifests and records).

## Design (zeros3.go §12a, "authority records in the live graph")
- **Literature.** Gupta/Mumick/Subrahmanian: counting is exact for non-recursive views; recursion needs DRed. Record bases form a DAG
  whose recorded depth strictly decreases (the scan already enforces it), so strata = depths and counting stays exact when nodes are
  resolved deepest first. Their Δ rules read the *old* base relation: a record can be replaced or retired before the mark, so each live
  node keeps the edges it was counted by. Differential dataflow retains difference traces for partially ordered versions; marks are
  totally ordered, so net Δ per mark is coalesced and discarded. Douglis et al.: reference counts fail under snapshots/fastcopy and
  error paths; here snapshots keep their roots, shared bases cost one count per referrer, and any irregularity refuses to a full scan.
- **Capture.** `authInvalidate(shas…)` now names the records whose visible state changed (publish/replace, retire, tombs, revived and
  GC-removed bodies; logged on every exit, a failed write included). A call naming none (format floor lowering, ungroup) or an overflow
  makes the log incomplete → rebuild. Group compaction and regrouping copy frames verbatim (`authInvalidateMoved`, no log entry).
  Representation roots likewise log their manifest UUID (publish, retire, GC and offline-GC removal). The maintaining process is the only
  writer, so the log is complete; it is taken before any record is read.
- **Graph.** Per live manifest an 8-byte object prefix and its side (CDC list or record). Per live record: in-counts from served
  manifests and from dependent records, plus its own chunks and bases. Per live UUID with a root: its closure. Orphan candidates
  (records and roots nothing persistent reaches) change only with a logged mutation or a node reaching zero, so GC's orphan lists need no
  directory listing. A manifest moves sides only when its object's record is logged (found by prefix, confirmed by reading it).
- **Proof kept.** Journal and snapshots every mark; newly live, loose and transient chunks checked; one rotation slice of manifests,
  records and roots re-read per mark (each must give exactly the edges it is counted by), namespace pages as before. Explicit passes,
  verify, repair and offline GC still run the full scan; an explicit pass audits the graph against it. When records or roots changed
  during its scan or the graph's own reads (logged, or in flight between becoming visible and being logged: the integration lane caught
  that window) the audit is reported inconclusive rather than dropping a correct graph. A placement observer still forces the full scan.

## Results (interleaved fresh processes; base = `graphAuthOn=false`, the DF49 admission; A/A = second cand copy)
| input | quiet/low-change pass CPU cand/base | alloc | rebuild (first, restart) | 20% churn | A/A |
|---|---|---|---|---|---|
| dev 20k, all served (3 reps) | 0.40–0.49 | 0.27 | 1.15–1.29 | 0.63 | 0.87–1.02 |
| dev 100k, all served (2 reps) | 0.34–0.41 (2.7 s → 1.0 s) | 0.26 | 1.01–1.10 | 0.66 | 0.91–1.21 |
| **untouched 60k**, half served, 75 side moves/epoch (3 reps) | 0.31–0.46 | 0.24 | 1.05–1.06 | 0.82 | 0.88–1.07 |
- Every run ended with an explicit pass whose audit matched its full scan. Post-pass heap is lower (100k: ~77 vs ~230 MiB); the graph is
  44 MiB at 100k objects + 100k records (~460 B per served object). Rebuild costs 1–29% more (graph construction); churn gains less.

## Correctness
- `zeros3_df82_test.go`: an independent from-scratch oracle (roots, sides, record in-counts, chunk counts, orphans) checked after every
  mark over migration, fan-in, chains (depth 3), replacement of a base, retirement, orphans then served, prune, snapshots, multipart,
  GC, revert-all and restart; transient records and roots; writers racing passes with optimize-style slices between them; SQLite
  representation roots (built, retired, rebuilt, orphaned, reclaimed). Native and `ZEROS3_G1_RETIRE_ALL=1`.
- Mutants (`code/mutants.py`, `raw/mutants.txt`): 9/10 killed (unlogged publish/retire, no side moves, no base propagation, stale edges,
  no orphan on death, unlogged root publish/retire, no root orphan). M9 (a live root replaced by a different closure) survives: the
  deterministic builder cannot produce one.
- `TestDF49GraphRebuildsOnBrokenPremise` now asserts the new admission, and the old one under the control.
- Focused regression (`raw/regression-*.txt`): maintenance, GC, FB03, B4, DF39–49, DF72, DF79, prune, snapshot, revert, rep, P4 families.

## Not done / limits
- Dead-file discovery, loose record pieces and placement plans remain O(store) per pass (IDEAS D82-I1..I3). No persisted graph: a restart
  rebuilds (1.05–1.29× one pass). Incremental pack usage still falls back to the full walk after packs are retired (D49-I2), measured at
  1 full walk per reclaiming epoch; not the bottleneck.
- Lab: copy `code/zeros3_df82lab_test.go.txt` to the root as a `_test.go` file and run `code/trace.sh` (`code/summ.py`).
