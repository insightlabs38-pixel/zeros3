# DF82 · Authority-aware incremental reachability

**Baseline:** research/next 4074ce8c (DF80_DF81_INTEGRATED). 4 vCPU guest, Go 1.27.0, no PMU. Receipts in `raw/`, harness in `code/`.

## Cost map (20k small objects, every object served by a delta record against one of 64 shared base pins)
- Scheduled mark on the DF48 memo (the graph refused stores with records): 390 ms CPU vs 10 ms for the DF49 graph without records;
  43% `authLoad` (every live record re-read every pass), 11% loose-chunk stats, the rest maps and GC. With the authority graph the whole
  pass is 57% `maintDeadFiles` directory walks; the mark is 17% (loose record-piece stats and the 1/8 rotation slice).

## Design (zeros3.go §12a, "authority records in the live graph")
- **Literature.** Gupta et al.: counting is exact for non-recursive views (recursion needs DRed); record bases form a DAG of strictly
  decreasing depth, so depth strata resolved deepest first keep counts exact, and since Δ rules read the *old* base relation each live
  node keeps the edges it was counted by. Differential dataflow's retained traces serve partial orders; marks are totally ordered, so net
  Δ is coalesced and discarded. Douglis et al.: refcounts fail under snapshots and error paths; here snapshots keep their roots, shared
  bases cost one count per referrer, and any irregularity refuses to a full scan.
- **Capture.** `authInvalidate(shas…)` names the records whose visible state changed (publish/replace, retire, tombs, GC removal; on
  every exit); naming none (floor lowering, ungroup) or overflow forces a rebuild; verbatim moves don't log. Roots log their UUID. The
  maintaining process is the only writer, so the log is complete; it is taken before any record is read.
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
- Every run ended with an audit matching the full scan. Post-pass heap lower (100k: ~77 vs ~230 MiB); graph 44 MiB at 100k objects +
  100k records. Rebuild costs 1–29% more (graph construction).

## Correctness
- `zeros3_df82_test.go`: a from-scratch oracle (roots, sides, record in-counts, chunk counts, orphans) after every mark over migration,
  fan-in, depth-3 chains, base replacement, retirement, orphans, prune, snapshots, multipart, GC, revert-all, restart; transient records
  and roots; writers racing passes; SQLite representation roots. Native and `ZEROS3_G1_RETIRE_ALL=1`.
- Mutants (`code/mutants.py`, `raw/mutants.txt`): 9/10 killed; M9 (a live root replaced by a different closure) survives: the
  deterministic builder cannot produce one. `TestDF49GraphRebuildsOnBrokenPremise` asserts the new admission (old one under the control).

## Integration (DF82 + DF83 on research/df82-83-integration; `raw/validation.txt`, `raw/integration*.txt`)
- Combined vs pin, authority-backed 60k trace: low-change passes 0.37–0.44× CPU, churn 0.74×, rebuild 1.03–1.14×; every incremental
  usage equalled the full walk and the final audit matched. DF83 mixed load: PUT p99 4.70 → 2.22 ms, GET p99 369 → 249 µs.
- fast PASS; combined regression native PASS, retire-all PASS but for a process-wide heap bound polluted by other tests (isolated PASS).
  The authority stage found a DF82 audit window and a test that raced an offline command; both repaired and retested (affected coverage).
  Recovery (DF84/DF85 integrator, owner-authorized): DF83's five env-gated harness tests registered in the skip policy; those five
  strict retired-lane cases 5 skip, 0 unexpected, 0 failing. Published to research/next. Not a fully green final authority run (see raw).

## Not done / limits
- Dead-file discovery, loose record pieces and placement plans stay O(store) per pass (IDEAS D82-I1..I3). No persisted graph: a restart
  rebuilds. Usage still falls back to the full walk after packs retire (D49-I2): ~1 per reclaiming epoch, not the bottleneck.
- Lab: `code/zeros3_df82lab_test.go.txt` (or `lab_common` + `arm_*`) as root `_test.go` files; `code/trace.sh`, `code/summ.py`.
