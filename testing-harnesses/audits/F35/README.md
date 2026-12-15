# F35 · Durable ingest, publication and write economics

**Verdict: F35_COMPLETE (research). No engine change is recommended for adoption.** On this host the durable write
path is CPU- and scheduler-bound, not device-bound: at the knee of F31's mix I the device is about 21% busy, fsync
costs about 2% of server CPU, and SHA-256 plus MD5 are 64% of it. Of four arms, one passed confirmation: routing 1-4
MiB objects through the segment coordinator (`ZEROS3_SEGMENT_MAX_KIB=4097`, an existing switch) cut medium-PUT p50 by
15-17% under a modelled 2 ms flush (fsyncs per PUT -54%, Go run-queue delays over 1 ms -88%). It failed the frozen
held-out set: under the same modelled flush with small PUTs mixed in, small-PUT p99 rose 29-140% because segment seals
moved into the commit path. The two native prototypes (bulk byte admission P1, bulk-hash yield P2) move latency from
medium to small requests: P1 cut latency-sensitive p99 by 37-67% in every loaded cell while raising medium-PUT p99 by
80-437%; P2 cut it by 29-40% in the mixed cells but did not confirm (pairs -37%, -33%, +6%) and broke the ingest p99
guardrail. Both are reported as Pareto alternatives, not wins. The DF75 random-content footprint regression is still
present and larger for 1-4 KiB objects (+10.5% bytes per payload byte after gc+repack); its cause is now located.

Pin: `research/next` 619728c8156c3cf814211c0eee9e356c83e35194 (same as F34; DF95-98 heads were not qualified, STATE.md
history). Engine source and defaults unchanged. Branch `audit/f35-durable-write-economics`, this directory only.

## Best results (paired, interleaved, oracle-checked; medians of relative deltas)

| what | where | result | status |
|---|---|---|---|
| C2: 1-4 MiB objects in segments | S8 (put_med 60/s, modelled 2 ms flush) | put_med p50 -17% [-17, -15, -17] (band 5%); p99 -11%; fsync/PUT -54%; run-queue >1 ms -88% | confirmed win; failed held-out H2 |
| C2 | H2 (S1 mix under modelled flush, 450/s) | LS p99 +71% [+71, +29, +140]; put_med p99 +40%; CPU/GiB +6.8% | held-out loss |
| C2 | H3 (S1 mix, empty store) | LS p99 +2% [+4, -44, +2]; put_med p50 -30% | neutral on primary |
| P1: bulk byte admission | S2/S4/S7 | LS p99 -46% / -67% / -66%; put_med p99 +80% / +223% / +437% | Pareto (guardrail) |
| P2: yield every 1 MiB of bulk hashing | S2/S4 | LS p99 -29% / -40%; ingest p99 +27-46% | rejected by guardrail; exploratory confirmation -37/-33/+6% |
| C1: no pipelined ingest (DF60) | S4 | screening LS p99 -13%; confirmation +8/+4/-10% | not confirmed |
| DF75 footprint | pin, random 1-4 KiB | txn 1.255 vs split 1.137 bytes per payload byte after gc+repack (+10.5%, 3 seeds) | regression present |

## Write-path map (pin 619728c81, units store, measured with the lab sync seam)

One PUT, by size class (S3 single-part, known Content-Length, signed with UNSIGNED-PAYLOAD):

| step | <1 MiB (segment path) | 1-4 MiB (direct pack) | >=16 MiB (pack, pipelined) |
|---|---|---|---|
| admission | ingest slot (max(8,4xGOMAXPROCS), 30 s then 503), space admit | same | same |
| hashing per payload byte | chunk SHA-256 (first chunk shared with the object digest), object SHA-256, MD5 ETag | chunk SHA-256, object SHA-256, MD5, pack body SHA-256 (writer goroutine), staged-pack re-read and per-record SHA-256 (verifyPackExact) | same as 1-4 MiB, spread over pipeline workers |
| data writes | none until commit: records ride in the unit's segment write | pack staging file written by the async pack writer | same, plus background early fsync every 16 MiB |
| data barriers | none of its own | pack fsync (packBuilder.Finish), rename into packs/, pack-dir fsync (syncDirShared, rarely coalesced) | early fsyncs + Finish fsync, rename, dir fsync |
| commit | root group (commitQueue, combining, cut at 8 MiB of records) -> journal lock -> one segment write + fsync holding records + publication unit | root group -> journal lock -> segment write + fsync of the unit only | same as 1-4 MiB |
| journal | frames appended to visibility.log without fsync; fsynced before a segment seal (txnBeforeSeal) | same | same |
| fsyncs per PUT measured | 0.93-1.0 (one segment fsync per root group; group size 1.1-2) | ~2.5-3 (Finish, dir, unit) | 3.6 at 16 MiB (0.6 early, Finish, unit, dir) |

Observations from the trace:
- The segment manager's own batching never fires with units: a txn commit holds the journal
  lock while it waits for segment leadership, so each segment batch has one member (a root
  group). Grouping happens one level up, in the root commitQueue.
- No duplicate payload write: write_bytes ~= payload (device bytes/payload 1.00-1.03 at 1-4 MiB);
  the temporary pack is renamed, not copied; a segment seal hard-links, not copies.
- Durable publication's extra cost is CPU, not I/O: of 5 hash passes per pack-path payload byte,
  two (pack body SHA-256, staged verify) exist only for publication; they were ~19% of server
  CPU at 800 req/s of mix I (CPU profile prof_I_800).
- The journal is not fsynced per commit (units make the segment fsync the commit point).

Why grouping is thin: `commitTxn` takes the journal lock (`appendFramesWith`) and then waits for segment leadership
while holding it, so at most one root group reaches the segment leader at a time; `seg.batches == seg.members` in
every scored run. Cross-request grouping happens only in the root `commitQueue`, at 1.1-2 members per commit at 500-600
req/s. DF67 measured 5-20 requests per segment batch before units became the default (DF75). F35 did not prototype a
change to this lock order (it changes the publication protocol that DF56's kill lane validated); IDEAS.md 1.

## Prior-work crosswalk

| prior | what it established | what F35 did with it |
|---|---|---|
| F31 (resource architecture) | ~1.5 fsyncs per acknowledged write; dir-fsync coalescing shared 0.3-3.5% of rounds; sync workers 1/16 and a 32 MiB batch were neutral (0.98-1.01x); knee near 900 req/s inferred write-bound; global governor, byte-lending ledger and PSI shrinking rejected; IDEAS 3 = ingest admission by bytes in flight | Re-measured the knee with the device's busy time and a CPU profile: on this host the knee is CPU-bound (2.4 of 3 cores, device 21% busy), so F31's write-bound inference does not hold here. Did not retest worker counts. Tested IDEAS 3 as P1 (per-store, pack path only, no ledger). Cross-request grouping traced at the level where it now happens. |
| F34 (random-access representation) | pinned the same engine 619728c81; read-side representation | no overlap; F35 measured no read-side index construction cost on the write path beyond pack publication. |
| DF56, DF75 (publication units, default since DF75) | one segment write + fsync publishes a root group (records + HMAC'd journal frames); journal fsynced only before a seal; durability is the Linux fsync contract, never power loss | Write-path map confirms 0.9-1.0 fsync per small PUT; found that the segment manager's own batching no longer fires (each segment batch is one root group) because a unit commit holds the journal lock while it waits for segment leadership. |
| DF67 (small-object segments) | before units, segment group commit filled 5-20 requests per batch; removed the leader's running SHA-256 | With units the root commitQueue groups only 1.1-2 per commit at 500-600 req/s; the 5-20 occupancy DF67 measured is gone (finding for IDEAS). |
| DF60 (pipelined ingest) | pipeline from 2 MiB, GOMAXPROCS/2 slots, MD5 is the critical lane | C1 disables the pipeline to test whether pipelined hashing of medium PUTs crowds latency-sensitive work. |
| DF65 (pack staging and publication) | publishing a pack is hash-bound; body hash while writing and payload re-hash on readback are "contractual" | Confirmed (two publication-only SHA-256 passes ~19% of server CPU at the mix knee). F35 does not remove them (contract); IDEAS records the one change that could. |
| DF20, DF47, DF48, DF72, DF83, DF85 (maintenance) | lifecycle write amplification, repack carry, incremental maintenance, optional-maintenance fan-out yields to foreground (DF83) | S4 measures maintenance progress as a guardrail so no arm wins by starving repack/gc. |
| DF75 random-content footprint (+6%) | txn units 5,312,713 vs split 4,998,808 bytes after gc+repack, random content | Re-measured at the pin (section "Footprint"). |

## Literature and real systems

- **Group commit with a single leader.** RocksDB `WriteThread::JoinBatchGroup` / `EnterAsBatchGroupLeader`:
  one leader at a time collects the queued writers' batches up to a byte limit and issues one WAL write and one sync
  for all of them; followers wait. ZeroS3's root commitQueue is the same shape. Aether (Johnson et al., VLDB 2010)
  shows that holding locks across the log flush serialises commits and proposes early lock release and flush
  pipelining; F35 found the same shape one level down (a unit commit holds the journal lock while it waits for
  segment leadership, so the segment leader never sees a second member).
- **Flush merging in the block layer.** Linux `block/blk-flush.c`: flushes are double-buffered, and requests that
  arrive while a flush is in flight complete together with the next one. F35's D1 device model copies this rule
  (a request is served by the first flush cycle that starts after it arrives).
- **fsync entanglement.** Split-level I/O scheduling (Yang et al., SOSP 2015): in ext4 ordered mode one file's
  fsync waits on a journal commit that carries other files' data, an inversion that made SQLite tails 4x longer
  until the scheduler split the levels; iJournaling (ATC 2017) and barrier-enabled I/O (FAST 2018) attack the same
  cost. In ZeroS3 the pack-path PUT pays 2-3 fsyncs on different files (pack, packs/ directory, segment) that share
  one ext4 journal, so a medium PUT's fsync can delay a small PUT's unit fsync.
- **Internal work versus foreground.** SILK (Balmau et al., ATC 2019): an LSM's internal operations take only the
  bandwidth the clients leave, flushes and low-level compactions are prioritised, and the rest is preemptible;
  p99 fell by up to two orders of magnitude. DF83 already applies the idea to optional compression; F35's S4 and
  guardrail check that no arm starves maintenance.
- **Admission by cost, not by count.** SEDA (Welsh et al., SOSP 2001) and Breakwater (Cho et al., OSDI 2020) admit
  by measured queueing delay or credits instead of a fixed number of requests. P1 is the byte-cost form of this
  idea for the pack path (F31 IDEAS 3).
- **Scheduler delay as the hidden cost.** Go preempts a goroutine that runs past `forcePreemptNS` = 10 ms
  (runtime/proc.go); CPU-bound hash loops can therefore hold a P for up to 10 ms before a latency-sensitive
  goroutine runs. "The Tail at Scale" (Dean and Barroso, 2013) is the general argument that such millisecond
  stalls dominate p99. P2 tests explicit yields in bulk hash loops.
- **Crash evidence.** ALICE (Pillai et al., OSDI 2014) and CrashMonkey (Mohan et al., OSDI 2018) show that
  process-kill tests do not exercise reordering the page cache and device may do at power loss; dm-log-writes
  replays recorded block writes to test that. F35's kill test is process kill only; the evidence boundary is stated
  in "Failure semantics".

## Frozen methodology (FROZEN.md, commit b904596ce, before any scored run)

- Host: 4 vCPU Firecracker guest, 15 GiB, ext4 on virtio; server in cpuset 0-2 (GOMAXPROCS 3), open-loop load
  generator `f35load` on cpu 3. Root filesystem remounted `barrier` for all scored runs (it was `nobarrier`: fsync
  sent no FLUSH). **D0** = real device and FLUSH; **D1** = D0 plus a *modelled* 2 ms flush with block-layer merging in
  the lab sync seam (labelled modelled everywhere).
- Lab binary = pin + sync seam, counters, phase timers (`code/mklab*.py`, `code/*.go.txt`), plus the P1/P2 patch with
  both switches off for B. All arms run the same binary; they differ only in environment.
- Cells S1-S8 (FROZEN 4), 5 s warm-up, 20 s measured, fixture F1 (1.7 GB txn store) copied fresh, caches dropped,
  latency from intended arrival. Primary: LS p99 and put_small p99 (S1-S4, S7), put_med p50/p99 (S5, S8), put_small
  p99 and fsyncs/PUT (S6).
- Oracle on every run: every acknowledged PUT's ETag must be the body MD5, and every key must read back as an
  acknowledged PUT not superseded by a later-started acknowledged one. Bodies are regenerated from logged seeds after
  the run, so the client does no hashing while measuring.
- Statistics: A/A 3 pairs per cell -> band (floors 10% p95/p99, 5% p50/CPU/throughput); screening 1 pair; confirmation
  3 fresh pairs, median beyond band and all same sign; guardrails as FROZEN 7; held-out H1-H3 after the composite.

### Post-freeze changes (all harness; none touches scoring rules or arms)

1. **run1.sh waits for the server to exit** (22:00Z, after 4 S1 A/A runs). The old script signalled the wrapper
   shell, not the server, and deleted the store while the server's deferred close was sealing a segment; that logged
   "sealing segment ... no such file" at shutdown (2 runs). With the fix no shutdown error appeared in any later run,
   including maintenance runs and kill tests. Not an engine bug.
2. **Void runs** (client lag p99 >= 15 ms) are retried up to 4 times and void pairs are repeated whole (both members);
   earlier void files were deleted by run1.sh's directory reset. Superseded pairs are kept in raw/scored/_superseded.
3. **f35load**: `-rndbody` (uniform random bodies, footprint check) and `-inflight` (kill-test oracle: an unacknowledged
   PUT may or may not have landed; a key with only unacknowledged PUTs may be absent). Not used in scored runs.
4. **Environment restart at 23:56Z** (container reboot): the mount came back `nobarrier`, cgroups and the lease
   renewer were gone. Barrier was remounted (500 FLUSH per 500 O_DSYNC writes, 0.23 ms each), cgroups recreated with
   the frozen cpusets, the renewer restarted. The host came back slower (S4 baseline CPU per GiB 8.9 -> 9.7-9.8 s, LS
   p50 5-8 -> 18-20 ms). Screening and confirmation are all before the restart; held-out, correctness and footprint
   runs are after it. Only pairs run in the same environment are compared. One P2 exploratory pair that straddled
   the restart was superseded and rerun.

## Results

### Hypotheses

- **H1 (knee CPU-bound): supported.** Mix I at 300/600/900/1200 req/s used 0.89/1.71/2.43/2.57 cores with device
  utilisation <= 0.22 and drops from ~900/s. Profile at 800/s: SHA-256 43%, MD5 21%, syscalls 20%, CDC 7%, fsync ~2%.
  F31's "write-bound" inference does not hold on this host.
- **H2 (interference = run-queue delay first): supported, with flush second.** Alone, small PUTs had p50 1.8 ms and
  p99 26 ms; with concurrent medium PUTs, 13-16 ms and 118-143 ms (barrier) or 6.1 and 59.5 ms (nobarrier). 23-26% of
  Go scheduling events waited over 1 ms in S1 (about 0 alone). Root commit took 7-8 ms against a 2 ms leader cycle:
  queueing, not the device.
- **H3 (pipelined ingest costs more than it saves): not confirmed.** One screening win (S4 -13%), confirmation
  +8/+4/-10%; S2 +6% with list/put_med/ingest p99 +16-22% (Pareto). The DF60 pipeline is not the interference source.
- **H4 (medium objects in segments): mechanism yes, economics conditional.** fsyncs/PUT -51 to -55% and run-queue
  >1 ms -78 to -95% in every cell; root commit +74 to +721% because a seal (index, footer, fsync, staged verify) now
  runs inside a commit. Confirmed for put_med alone under the modelled slow flush; lost in S4 (LS p99 +85%) and H2.
- **H5 (bytes-in-flight admission): mechanism yes, rejected as a default.** It protects latency-sensitive classes by
  queueing bulk bodies, so it shifts rather than removes latency; at 800/s (void cell, exploratory) put_med p50 rose
  from 72 to 798 ms. Never helps S5/S8 (put_med alone).
- **H6 (cooperative yield): direction yes, not confirmed.** LS p99 -29% (S2), -40% (S4), with ingest p99 +27-46%.
- **H7 (maintenance): partly.** At 600/s maintenance added ~0.5 core and doubled tails; writer_wait 100-350 ms per
  20 s window. Every S4 run finished the same backlog (9 passes, 421 MB written, 680 MB reclaimed), so no arm reduced
  maintenance progress, but the guardrail could only have caught gross starvation (thin spot).

### Screening, confirmation and held-out tables (generated by code/tables.py; raw/scored/compare_*.txt)

A/A bands (p99): S1 54%, S2 14% (LS) / 35% (put_small), S4 11%/10%, S5 70% (put_med), S6 61%, S7 54%, S8 11%.
S3 (800/s) is void: the one-core load client's lag p99 was 15-18 ms in 10 of 14 runs and no A/A pair survived.
H1 is void for the same reason (client lag 23-27 ms on every try: 24 MiB bodies at 10/s).

#### screen

| cell/arm | primary: median delta [pairs] (band), B -> arm | mechanism (median delta) | guardrail breaches | Pareto (non-primary p99 beyond band) | decision |
|---|---|---|---|---|---|
| S1/C1 | LS.p99 -23% [-23%] (54%), 103.5->80.0; put_small.p99 -23% [-23%] (54%), 103.5->80.0 | sched_gt1ms -2%, fsync_per_put +3%, cpu_s_per_gib -3%, root_commit -13% | - | - | no |
| S1/C2 | LS.p99 -40% [-40%] (54%), 136.8->82.1; put_small.p99 -40% [-40%] (54%), 136.8->82.1 | sched_gt1ms -81%, fsync_per_put -51%, cpu_s_per_gib +3%, root_commit +84% | - | - | no |
| S1/P1 | LS.p99 -37% [-37%] (54%), 146.9->92.3; put_small.p99 -37% [-37%] (54%), 146.9->92.3 | sched_gt1ms -6%, fsync_per_put +12%, cpu_s_per_gib -1%, root_commit -55% | put_med.p99 +106% (>2x band 46%) | - | no |
| S1/P2 | LS.p99 -38% [-38%] (54%), 198.5->122.9; put_small.p99 -38% [-38%] (54%), 198.5->122.9 | sched_gt1ms -5%, fsync_per_put +11%, cpu_s_per_gib -7%, root_commit -40% | - | - | no |
| S2/C1 | LS.p99 +6% [+6%] (14%), 70.8->75.3; put_small.p99 +18% [+18%] (35%), 96.8->114.2 | sched_gt1ms +8%, fsync_per_put -3%, cpu_s_per_gib +4%, root_commit +23% | - | ingest.p99 +16%; list.p99 +19%; put_med.p99 +22% | no |
| S2/C2 | LS.p99 +6% [+6%] (14%), 61.7->65.3; put_small.p99 +24% [+24%] (35%), 82.3->102.2 | sched_gt1ms -31%, fsync_per_put -35%, cpu_s_per_gib -4%, root_commit +74% | - | - | no |
| S2/P1 | LS.p99 -46% [-46%] (14%), 57.3->30.8; put_small.p99 -50% [-50%] (35%), 87.8->43.9 | sched_gt1ms -22%, fsync_per_put +6%, cpu_s_per_gib +4%, root_commit -29% | put_med.p99 +80% (>2x band 18%) | - | no |
| S2/P2 | LS.p99 -29% [-29%] (14%), 66.1->46.7; put_small.p99 -29% [-29%] (35%), 85.6->61.0 | sched_gt1ms +12%, fsync_per_put +2%, cpu_s_per_gib +4%, root_commit -14% | ingest.p99 +46% (>2x band 10%) | - | no |
| S4/C1 | LS.p99 -13% [-13%] (11%), 128.7->111.5; put_small.p99 -11% [-11%] (10%), 171.0->151.8 | sched_gt1ms +19%, fsync_per_put +7%, cpu_s_per_gib -4%, root_commit -25%, maint_progress +34% | - | - | promote |
| S4/C2 | LS.p99 +85% [+85%] (11%), 102.2->189.4; put_small.p99 +94% [+94%] (10%), 139.1->269.1 | sched_gt1ms -20%, fsync_per_put -44%, cpu_s_per_gib +5%, root_commit +179%, maint_progress +0% | ingest.p99 +42% (>2x band 10%) | put_med.p99 +21% | no |
| S4/P1 | LS.p99 -67% [-67%] (11%), 124.5->41.2; put_small.p99 -68% [-68%] (10%), 165.8->52.8 | sched_gt1ms -22%, fsync_per_put +14%, cpu_s_per_gib +2%, root_commit -57%, maint_progress +0% | ingest.p99 +135% (>2x band 10%); put_med.p99 +223% (>2x band 13%) | - | no |
| S4/P2 | LS.p99 -40% [-40%] (11%), 97.7->58.9; put_small.p99 -46% [-46%] (10%), 141.6->77.1 | sched_gt1ms +19%, fsync_per_put +5%, cpu_s_per_gib +2%, root_commit -28%, maint_progress +7% | ingest.p99 +27% (>2x band 10%) | - | no |
| S5/C1 | put_med.p50 +18% [+18%] (6%), 17.1->20.3; put_med.p99 +11% [+11%] (70%), 52.1->58.1 | sched_gt1ms -3%, fsync_per_put +0%, cpu_s_per_gib +1%, root_commit -20% | - | - | no |
| S5/C2 | put_med.p50 +10% [+10%] (6%), 17.2->19.0; put_med.p99 -25% [-25%] (70%), 61.5->46.3 | sched_gt1ms -86%, fsync_per_put -53%, cpu_s_per_gib +2%, root_commit +721% | - | - | no |
| S5/P1 | put_med.p50 +5% [+5%] (6%), 17.1->17.9; put_med.p99 +11% [+11%] (70%), 56.6->62.6 | sched_gt1ms -4%, fsync_per_put +1%, cpu_s_per_gib +1%, root_commit -15% | - | - | no |
| S5/P2 | put_med.p50 -1% [-1%] (6%), 17.3->17.2; put_med.p99 +4% [+4%] (70%), 55.2->57.6 | sched_gt1ms -21%, fsync_per_put +0%, cpu_s_per_gib +1%, root_commit +7% | - | - | no |
| S6/C1 | put_small.p99 +36% [+36%] (61%), 8.0->10.8; fsync_per_put +4% [+4%] (6%), 0.6->0.6 | sched_gt1ms -8%, fsync_per_put +4%, cpu_s_per_gib -5%, root_commit +27% | drops | - | no |
| S6/C2 | put_small.p99 +12% [+12%] (61%), 12.0->13.4; fsync_per_put +3% [+3%] (6%), 0.6->0.6 | sched_gt1ms -23%, fsync_per_put +3%, cpu_s_per_gib -4%, root_commit +1% | - | - | no |
| S6/P1 | put_small.p99 +172% [+172%] (61%), 10.7->29.0; fsync_per_put -2% [-2%] (6%), 0.6->0.5 | sched_gt1ms -11%, fsync_per_put -2%, cpu_s_per_gib +3%, root_commit +9% | - | - | no |
| S6/P2 | put_small.p99 -4% [-4%] (61%), 11.3->10.8; fsync_per_put -4% [-4%] (6%), 0.6->0.5 | sched_gt1ms +32%, fsync_per_put -4%, cpu_s_per_gib +3%, root_commit +10% | drops | - | no |
| S7/C1 | LS.p99 -7% [-7%] (54%), 96.2->89.2; put_small.p99 -7% [-7%] (54%), 96.2->89.2 | sched_gt1ms +10%, fsync_per_put -3%, cpu_s_per_gib +7%, root_commit +7% | cpu/GiB +6.8% | - | no |
| S7/C2 | LS.p99 +36% [+36%] (54%), 96.4->131.0; put_small.p99 +36% [+36%] (54%), 96.4->131.0 | sched_gt1ms -81%, fsync_per_put -55%, cpu_s_per_gib +1%, root_commit +135% | - | - | no |
| S7/P1 | LS.p99 -66% [-66%] (54%), 121.2->41.3; put_small.p99 -66% [-66%] (54%), 121.2->41.3 | sched_gt1ms -36%, fsync_per_put +16%, cpu_s_per_gib -1%, root_commit -34% | put_med.p99 +437% (>2x band 46%) | - | no |
| S7/P2 | LS.p99 -14% [-14%] (54%), 95.0->81.6; put_small.p99 -14% [-14%] (54%), 95.0->81.6 | sched_gt1ms -2%, fsync_per_put +7%, cpu_s_per_gib -3%, root_commit -19% | - | - | no |
| S8/C1 | put_med.p50 +8% [+8%] (5%), 27.5->29.6; put_med.p99 +10% [+10%] (11%), 65.4->72.2 | sched_gt1ms +1%, fsync_per_put -1%, cpu_s_per_gib -0%, root_commit -0% | - | - | no |
| S8/C2 | put_med.p50 -20% [-20%] (5%), 28.4->22.9; put_med.p99 -5% [-5%] (11%), 73.0->69.4 | sched_gt1ms -95%, fsync_per_put -54%, cpu_s_per_gib -2%, root_commit +159% | - | - | promote |
| S8/P1 | put_med.p50 +2% [+2%] (5%), 28.0->28.4; put_med.p99 +21% [+21%] (11%), 66.1->79.7 | sched_gt1ms -11%, fsync_per_put +4%, cpu_s_per_gib +2%, root_commit +0% | - | - | no |
| S8/P2 | put_med.p50 -3% [-3%] (5%), 28.6->27.7; put_med.p99 +5% [+5%] (11%), 77.0->80.9 | sched_gt1ms -9%, fsync_per_put +1%, cpu_s_per_gib -4%, root_commit -4% | - | - | no |

#### confirm

| cell/arm | primary: median delta [pairs] (band), B -> arm | mechanism (median delta) | guardrail breaches | Pareto (non-primary p99 beyond band) | decision |
|---|---|---|---|---|---|
| S4/C1 | LS.p99 +4% [+8%, +4%, -10%] (11%), 86.3->89.1; put_small.p99 +8% [+8%, +8%, -17%] (10%), 118.8->120.9 | sched_gt1ms -1%, fsync_per_put +1%, cpu_s_per_gib -0%, root_commit -12%, maint_progress +0% | - | - | no win |
| S4/P2 | LS.p99 -33% [-37%, -33%, +6%] (11%), 161.2->107.6; put_small.p99 -37% [-38%, -37%, +0%] (10%), 211.4->141.3 | sched_gt1ms +21%, fsync_per_put +4%, cpu_s_per_gib +2%, root_commit -28%, maint_progress +0% | ingest.p99 +31% (>2x band 10%); ingest.p99 +32% (>2x band 10%); ingest.p99 +48% (>2x band 10%) | - | no win |
| S8/C2 | put_med.p50 -17% [-17%, -15%, -17%] (5%), 24.7->20.7; put_med.p99 -11% [-11%, -5%, -18%] (11%), 61.4->57.2 | sched_gt1ms -88%, fsync_per_put -54%, cpu_s_per_gib +2%, root_commit +155% | - | - | WIN |

#### heldout

| cell/arm | primary: median delta [pairs] (band), B -> arm | mechanism (median delta) | guardrail breaches | Pareto (non-primary p99 beyond band) | decision |
|---|---|---|---|---|---|
| H2/C2 | LS.p99 +71% [+71%, +29%, +140%] (10%), 109.4->193.9; put_small.p99 +71% [+71%, +29%, +140%] (10%), 109.4->193.9 | sched_gt1ms -79%, fsync_per_put -55%, cpu_s_per_gib +4%, root_commit +152% | cpu/GiB +6.8%; put_med.p99 +40% (>2x band 10%) | - | no win |
| H3/C2 | LS.p99 +2% [+4%, -44%, +2%] (10%), 112.3->113.2; put_small.p99 +2% [+4%, -44%, +2%] (10%), 112.3->113.2 | sched_gt1ms -78%, fsync_per_put -52%, cpu_s_per_gib +3%, root_commit +106% | - | - | no win |

S6/P1's put_small p99 +172% is noise: P1 never engages for bodies under 1 MiB and S6 has only 16-64 KiB PUTs. It
shows how far a single pair can move p99 in a put-heavy cell. The confirmation table includes P2 in S4 as an
exploratory run (P2 was not promoted); its third pair ran after the host restart.

## Pareto tradeoffs

- **Small-request tails versus medium-request tails (P1, P2, C2).** Every arm that lowered latency-sensitive p99 did
  it by delaying bulk work: P1 queues it (put_med p99 up to 5x), P2 slows its hashing (ingest p99 +27-46%), C2 makes
  some small commits wait behind seals. None added capacity: completed req/s never moved by more than 2% and CPU per GiB
  by at most 7% in any valid pair. A deployment that values small-object latency over medium-object latency could choose P1 knowingly; the
  frozen rules (no class may lose more than 2x its band) reject it as a default.
- **Fewer fsyncs versus longer commits (C2).** Halving fsyncs per PUT pays only when flush is slow and small requests
  do not share the commit path (S8). On D0 the flush is 0.1-0.2 ms and the saving is invisible.
- **Footprint.** C2 stores 1.5% fewer bytes after repack (13 packs instead of 104) and is neutral at run end.

## Native patch details (patches/f35-bulk-admission-yield.patch, against zeros3.go at 619728c81)

Both mechanisms are off unless their environment switch is set; with both unset the binary's behaviour is the pin's
(the gate is never consulted and the yield counter is never created). No format, record, identity, ETag, checksum,
barrier, ordering or acknowledgement change.

**P1, bulk byte admission (`ZEROS3_BULK_ADMISSION=on`).** `ingestRequestBody` asks `bulkGateFor(ContentLength)`
before it takes an ingest slot. Bodies that would go to the segment path (`segFor`) or are under 1 MiB, and bodies of
unknown length, bypass the gate. Others acquire `min(size, budget)` bytes from `bulkByteGate`, budget
`(GOMAXPROCS-1) x 4 MiB` (8 MiB here: the server's cpuset gives GOMAXPROCS 3). Waiters queue FIFO and never overtake (a small waiter behind a
large one waits), so large PUTs cannot starve. A waiter leaves on request cancellation or after 30 s with the
existing `SlowDown` (503) error, the same contract as the ingest-slot timeout; a grant that races the timeout is
released and handed to the next waiter. The bytes are held for the whole of `ingestRequestBody` (read, hash, pack write, finish and staged verify) and
released when it returns, before `commitIngested`; the release is idempotent and deferred, so a failed or cancelled
ingest returns its bytes. The gate is per store; nothing is shared across stores or processes (F31's rejected ledger is not
revived).

**P2, bulk yield (`ZEROS3_BULK_YIELD=on`).** Every 1 MiB of bulk hashing, the loops that only run for pack-path
bodies call `runtime.Gosched()`: the request goroutine's chunk loop in `ingestStream` (when the body is not on the
segment path), the pack writer's body SHA-256 goroutine, `verifyPackStaged`'s per-run check, and the pipelined
ingest's stream and sum workers. A yield gives another runnable goroutine the P before the scheduler's own 10 ms
preemption would.

**Qualification** (raw/qual/): `go vet`; the F35 tests under the race detector; `scripts/validate.sh direct-pack`,
`direct-pack-life` (crash matrix, real kill, gc/repack/tier/bundle) and `cas-batch` with both switches on: all pass;
63 focused tests of the touched paths (segments, DF56/60/61/65/67/75/85, FB03, ingest, PUT) pass with both switches on.

**Tests** (`zeros3_f35_test.go`, in the patch): gate accounting and FIFO no-overtaking; oversize, unknown-length and
cancellation; removing the head waiter admits the next; `bulkGateFor` routing; an end-to-end run of 24 concurrent
PUTs of 3 KiB-9 MiB through `httptest` with a 6 MiB budget and yields on, checking ETags, GET bodies and that the gate
drains to zero. Race detector, count 3.

C1 and C2 are existing engine switches (`ZEROS3_INGEST_ABLATE=nopipe`, `ZEROS3_SEGMENT_MAX_KIB`); no patch.

## Failure semantics and correctness evidence

- **Acknowledgement contract unchanged.** P1 adds waiting before ingest, never after commit; a wait ends in the
  existing `SlowDown` 503 at 30 s or on cancellation. P2 adds only yields. C2 routes 1-4 MiB objects through the
  existing segment path, whose durability (unit + records in one fsync, DF56/DF75) is unchanged.
- **Oracle:** passed in every scored, confirmation, held-out and correctness run (0 bad ETags, 0 mismatches, 0 GET
  errors). Negative control: one flipped body seed in a PUT log produced 1 bad ETag and 1 content mismatch (pass=false);
  the untampered log passed on the same store.
- **Kill tests** (`code/killtest.sh`, SIGKILL at 10-15 s into load, reopen, oracle with `-inflight`, clean shutdown,
  `verify -deep`): B, C2, P1+P2 on S1 load; C2 with maintenance on; P1+P2 with 48 MiB ingests. All pass; reopen
  0.12-0.23 s; about 4,870 acknowledged PUTs survived per S1 kill.
- **Store verify after maintenance load** (S4 mix, maintenance on, `verify -deep`): B, C2, P1+P2 OK; no server errors.
- **Evidence boundary:** process kill only. The page cache survives a SIGKILL, so these tests do not show what a power
  loss would leave (ALICE, CrashMonkey); there is no dm-log-writes or power-cut device here. D1 is a model of a slower
  flush, not a slower device.
- **Test note:** with `ZEROS3_SEGMENT_MAX_KIB=4097`, `TestFB03_PresenceWaitsForPublication/direct-pack` fails at the
  pristine pin too ("only 0 publication points checked"): its 1.5 MiB object no longer takes the direct-pack path.
  The test assumes default routing; it is not a correctness defect, but adopting C2 would need that test re-pointed.

## Footprint (FROZEN 8; raw/foot/footprint.txt)

DF75's random-content regression is **still present at the pin**. Fresh stores, uniform-random bodies, offline
`repack -apply`, `gc -apply`, `repack -apply`:

| bodies | split (bytes per payload byte) | txn units | txn vs split |
|---|---|---|---|
| 1-4 KiB, seeds 41/42/43 | 1.139 / 1.135 / 1.136 | 1.259 / 1.255 / 1.253 | +10.5% median |
| 16-64 KiB, seed 41 | 1.010 | 1.017 | +0.7% |

Cause (seed 44, `zeros3 stats` after gc+repack): one dead record of about 241 bytes per PUT (the publication unit;
1,205 dead records for 1,234 versions) stays in the pack. gc removes nothing (units are pack records, not loose
objects) and repack leaves the pack because it is 90% live, under DF20's 25% benefit rule. So "units stay until gc"
(DF75) is not what happens: they stay until their pack crosses the repack threshold. The cost is proportional to PUT
count, so it matters for tiny objects only (+10% at 1-4 KiB, +0.7% at 16-64 KiB, DF75's +6% in between). IDEAS.md 3.

## Reproducibility

- Binaries (sha256 prefix): zeros3.pin b6789d9c0a3bfbec, lab B/P1/P2 build zeros3.labP e0ca5653261f7546. Build:
  pin + `patches/f35-bulk-admission-yield.patch` (applies cleanly, checked) + `code/mklab.py` and `code/mklab2.py` +
  `code/f35sync.go.txt` and `code/zeros3_f35lab.go.txt` (rename to .go), `go build -tags f35lab`.
- Load tool: `code/f35load` (`go build`). Host setup: cgroup v1 cpusets f35srv=0-2, f35cli=3; `mount -o
  remount,barrier /`.
- Runs: `code/drive.py raw/scored/plan_*.txt` (screen, repair, confirm, held, held2), each run `code/run1.sh`, metrics
  `code/analyze.py`, decisions `code/compare.py scored {screen,confirm,heldout}`, tables `code/tables.py`. Kill tests
  `code/killtest.sh`; footprint `code/foot.sh`, `code/footc2.sh`. Per-run metrics, oracle, status and server logs are in
  raw/scored, raw/kill, raw/correct; request CSVs and PUT logs were not kept (size).

## Limitations and thin spots

- One host, one disk, 4 vCPUs; the load generator has one core. S3 (800/s) and H1 are void because the client lagged,
  so nothing here speaks for the saturated regime or for H1's 24 MiB mix.
- A/A noise is large in the put-heavy cells (p99 bands 54-70% in S1, S5, S6, S7); single-pair screening could not
  promote anything there. Confirmation used three pairs; that is little for p99.
- The host restarted mid-audit and came back about 9% slower in CPU per GiB; pre- and post-restart numbers are not
  compared with each other.
- D1 is modelled; there is no real slow device. fsync cost on a real slow SSD or network disk may differ.
- Process-kill crash evidence only. No power-loss, no fault-injecting block device.
- The maintenance guardrail saw the same finished backlog in every S4 run, so it only rules out gross starvation.
- Held-out cells used band floors (no held-out A/A); H2's loss is large enough not to depend on that.
