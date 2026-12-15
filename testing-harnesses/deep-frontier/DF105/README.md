# DF105: mixed-workload execution and durable publication economics

Baseline research/next fd67455d (DF103_COMPLETE). DF105 is the odd integrator and publisher; DF104 contributes metadata,
reachability and recovery. Host: 4 vCPU, Go 1.27, ext4 remounted with barriers (4 KiB O_DSYNC ~0.22 ms). Figures marked
"modelled" add a lab flush delay at every fsync (code/df105sync.go.txt, F35's seam with block-layer merging), applied
identically to both arms. Same-host interleaved A/B with an A/A arm throughout; medians of 3 reps unless noted.
Reproduction: code/ (mklab.sh builds a lab binary of any revision; ab*.sh, group.sh, absum.py, groupsum.py); data in raw/.

**C. Durable publication (engine changes).** Trace: ready root, then segment (records + HMAC'd unit, one fsync), then
journal frames (no fsync), then ack. Two paths paid more:
- *Idempotent publications* (authority imports, `IfUnchanged` sync commits) already hold a serial slot in the commit
  queue. They now commit there as a one-member root group through `runRootCommits`. The manifest and root frame share
  the unit's barrier, replacing a manifest segment fsync plus a separate journal fsync. Order, precondition, "unchanged"
  answers and failure handling are the queue's own. A failed unit fsync is not retried: the write is not acknowledged.
  A frame-write failure after a durable unit is redone at the next open, as DF56/DF75 define.
- *Closure components* of an imported authority object (<= 1 MiB each) are written by `componentSink` as segment
  records: one grouped flush, with no loose file, shard directory, rename or directory barrier, and nothing for DF101 to
  pack later. Larger components stay loose. Freshly fetched bytes are hash-verified as before; flush returns only
  once every component is durable.
- Result (raw/c-import-ab.txt; 24 imports whose bases the receiver holds): 6.75 fsyncs per import fall to 3.0. The
  6.75 is CAS shard dirs 1.67, file 1.04, directory 1.04, manifest segment, journal frame, authority record group. The
  3.0 is component segment, record group, unit. Per run, syncs go 162 to 72 on both the development and held-out
  namespaces.
  - Wall time: -26% to -39% on the real device, -43% to -48% modelled (0.5 or 2 ms flush); A/A within -9%/+6%.
  - CPU: -15% to -32%, but A/A spans -15%/+13%, so only the larger CPU deltas stand out from noise.
  - A fresh receiver (whole objects, no closure) is unchanged: 296 syncs either way.
- Semantics evidence (zeros3_df105_test.go):
  - ImportOneBarrier (txn on/off x lookahead 1/32): 0 journal fsyncs and imports..imports+1 units; no new loose
    files; exact content, deep verify, idempotent rerun and reopen.
  - OrderedPublication: a failed precondition writes no unit; beside 8 concurrent PUTs it commits with 0 journal fsyncs;
    a repeat answers unchanged with the same UUID and no unit; exactly 2 versions, also after reopen.
  - ImportFaults: ENOSPC and EIO on segment write/sync are not acknowledged and not visible, also after reopen; a retry
    succeeds.
  - KillDuringImports: SIGKILL at 11 cut points (chunks, record, manifest, segment before/after sync,
    apply-before-response) x {intact journal, journal truncated to its durable size}. Acked keys are exact, others hold
    one of their chain's versions, deep verify passes, two opens agree, and a rerun converges with exactly one version
    per import. These are process cuts, not power-loss evidence.
  - Mutations: either change reverted fails its test.
  - With every manifest retired (ZEROS3_G1_RETIRE_ALL) no closure is used; the import tests then assert that path,
    as DF99's do: nothing imported, each key replicated by chunks exactly once.
  - FB02 IfUnchanged journal-fault cases now run on the split (non-txn) writer, where the journal is still the barrier
    (precedent: DF75's TestJournal_PoisonedAfterWriteFailure). New txn cases: a unit fsync EIO does not land; a
    frame-write failure lands through the redone unit.
- Group commit (raw/a-group.txt, open-loop 8 KiB PUTs; latency from intended arrival):
  - Real flush, 200 to 2400 PUT/s: mean group 1.04 to 1.63, syncs/PUT 0.96 to 0.62, p50 ~1.1-1.3 ms.
  - Modelled 2 ms flush: groups 1.2 to 8.4, syncs/PUT 0.83 to 0.12, p50 4.2 to 5.7 ms.
  - Grouping is limited by arrivals in one leader cycle (p50 ~0.5 ms, ~3.3 ms with a 2 ms flush), not by the
    8 MiB cut. Pipelining could hide at most the CPU part, so the incumbent is kept.
  - Unexplained p99 spikes (30-70 ms) at low rates come with no extra syncs; they are not attributed.
  - Up to 2400 PUT/s used 13% of the host's CPU, so this lab did not reach F35's CPU knee.

**D. Maintenance migration (engine fix).** On DF101's 20k-file auth fixture, pass 0 packs 20064 loose files (3.8 MB
written, 82 MB of allocation freed), then later passes remove ~2078 empty shard directories each (`looseRmdirPass`).
- Defect: a pass that removed a slice and left the rest pending counted as "found nothing", so the store went idle and
  the runner skipped ticks for up to `maintIdleRecheck` (24 h). The rest of the backlog (17251 directories, ~70 MB of
  blocks) then drained one slice per day.
- Fix: a pending backlog (`ShardDirsPending`) keeps the store out of idle, and a pass that removed some while more are
  pending earns DF37's continuation. A pass that removes a few and leaves none pending still counts as idle (FB03's
  horizon). The backlog is also de-duplicated, since a rotation listing re-noted pending directories.
- Runner A/B (raw/d-runner-ab.txt, interval compressed to 5 s, 2000 GET/s open loop): the candidate drains all 17251
  directories 14.0 s after start in every rep (11 passes, 7 continuations). Base and A/A keep 15203 after 30 s, with 4
  skipped ticks. GET p99 during continuation passes is 1.20 ms, against 1.18 ms between passes and 1.18 ms during base's
  pass. That A/B also kept the store out of idle after any removal; the final pending-only rule drains in 15.1 s
  (1 rep, raw/d-runner-final.jsonl). Test: TestDF105ShardDirBacklogDrains (fails with the old idle rule), DF37 cases.
- Packing slices: pass 0's pack phase is the only interval above idle (at fan-out 4, GET p99 ~5 ms against 1.17 ms,
  within a ~0.7 s pass, once). Capping packing per pass would shorten that window only by keeping valuable data loose for more hourly passes.
  Narrowing its optional fan-out (DF83) lengthened pass 0 (663 to 763 ms) without lowering p99 (raw/d-narrow-ab.txt).
  Both were rejected.

**B. Resource-aware execution.**
- Mapping: import, proof and replication arrive through HTTP and are counted by `fgGate`. Maintenance and optimizer
  slices share one runner goroutine and never overlap. Deferred rep builds already yield.
- The lab's fan-out of 4 overstated foreground cost (raw/b-workers-ab.txt). At serve's default
  `-maintenance-workers` (GOMAXPROCS/2 = 2), pass-0 pack-phase GET p99 is 1.47 ms, against 4.7 ms at 4; the pass takes
  822 ms against 773 ms. Fan-out 1 adds nothing (1.95 ms; one rep hit 14 ms).
- The existing cap is already the resource-aware control, so no controller, governor or ledger was added. Pack-phase
  numbers are 3 reps over ~1000 samples each.

**A. Interference map.** Above idle (GET p99 1.17 ms at 2000/s): pack phase at fan-out 4 ~5 ms, at serve's 2 ~1.5 ms.
Drop, rmdir and continuation passes are at idle. Small PUTs show no rate-dependent p50 to 2400/s. Imports with bases
cost 3 fsyncs each. Host noise: idle p999 7-11 ms, generator lag up to 6-9 ms.

**Correctness receipts** (final DF105 tree, raw/focus3.re): native 536 pass, 57 skip, 0 fail (raw/focus3-native.txt.gz);
ZEROS3_G1_RETIRE_ALL=1 outside the authority suite 431 pass, 46 skip (lab panels), 0 fail (raw/focus3-retire.txt.gz);
targeted race over the DF105 tests and the idle/continuation tests, 10 pass (raw/race-df105.txt).

**Integration and gates** (raw/qualification.txt). research/df104 352ead7c6 (DF104_READY) merged into DF105_READY
cc37f3ea7; conflicts only in generated blocks (source map re-pointed, rgProducerSource regenerated, rgProducerSums
identical). The merge alone failed fast on TestFB10PartPageReplayAndReconciliation, also failing on DF104's tip: DF104's
journalRoots returns reachUpload, whose part list the test indexed as the old part-number map. The test now finds
part 1 by number, with its assertion unchanged. On the frozen tree 5dfb69ed5, once each with T1_FRESH=1:
- fast: PASS (116 s), 2296 selected, 2004 pass, 292 skip, 0 failing, both maps PASS.
- authority: PASS (880 s). Retire-all lane: 2549 selected, 2267 pass, 282 skip, 0 unexpected skips, 0 failing. Native
  lane: 120 selected, 109 pass, 11 skip.
Not run: authority-race, broad race, root-qualify/full root, validate.sh qualify/all/normal. Future research: IDEAS.md.
