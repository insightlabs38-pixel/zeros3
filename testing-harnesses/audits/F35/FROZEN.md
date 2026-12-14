# F35 frozen methodology (committed before any scored run)

Engine pin: 619728c8156c3cf814211c0eee9e356c83e35194 (see STATE.md for why not head).
Everything below was fixed after profiling only (runs named p_*, k_*, x_*, y_*, m_*, e_*,
f_*, g_*, t_* in raw/exploration/, all unscored). Any change after this commit is listed
in README "Post-freeze changes" with its reason.

## 1. Host, device conditions and evidence boundary

- 4 vCPU Firecracker guest, 15 GiB RAM, virtio disk (ext4, write cache write-back).
- Server pinned to cpus 0-2 (cgroup cpuset f35srv), load generator to cpu 3.
- The root filesystem was mounted `nobarrier` when the audit started (fsync sent no
  device FLUSH). All scored runs use `barrier` (remounted; diskstats flush counter moves,
  4 KiB O_DSYNC 0.13 -> 0.22 ms). Condition **D0** = real device, real FLUSH.
- Condition **D1** = D0 plus a *modelled* slower flush: the lab sync seam adds a 2 ms
  flush service time after each successful fsync, with block-layer style merging (a
  request is served by the first flush cycle that starts after it arrives; every request
  waiting at a cycle start shares it). D1 results are labelled modelled everywhere.
- No power-loss device, no dm-log-writes, no fault-injecting block device here. Crash
  evidence is process-kill only, plus the engine's own fault seams in focused tests.

## 2. Hypotheses (from profiling, before prototypes)

- **H1 (bottleneck)**: on D0 the write knee is CPU-bound (hashing), not sync-bound;
  durable syncs cost <5% of server CPU. Measured, not an arm.
- **H2 (interference mechanism)**: concurrent medium (1-4 MiB) PUTs inflate small PUT
  and GET tails mainly through Go run-queue delay caused by CPU-heavy bulk hashing, and
  secondarily through shared flush/writeback; group commit timing is not the cause.
- **H3 (pipelined ingest)**: pipelining 2-4 MiB bodies (DF60) costs more CPU per byte and
  run-queue delay than it saves under concurrent load (arm C1).
- **H4 (medium objects through the segment coordinator)**: routing <=4 MiB objects into
  segments (one grouped fsync per batch, no per-request pack, dir sync or pack identity
  hash) lowers medium PUT latency and fsyncs/PUT, most on D1, at some seal and
  write-amplification cost (arm C2).
- **H5 (write-cost-aware admission)**: a per-store bytes-in-flight budget for bulk
  (pack-path) bodies, small segment-path bodies bypassing it, protects latency-sensitive
  classes' p99 without losing throughput (arm P1).
- **H6 (cooperative bulk yield)**: yielding the processor every ~1 MiB of bulk hashing
  cuts run-queue delay for latency-sensitive goroutines at small CPU cost (arm P2).
- **H7 (maintenance)**: maintenance passes raise PUT tails through writer quiescence
  (writer_wait_ms) and repack CPU rather than through syncs; the arms must not win by
  reducing maintenance progress.

## 3. Arms

- **B**: pinned engine, lab build (sync seam + counters only).
- **C1**: B with `ZEROS3_INGEST_ABLATE=nopipe` (existing switch).
- **C2**: B with `ZEROS3_SEGMENT_MAX_KIB=4097` (existing switch; segSinkMaxBytes stays 4 MiB).
- **P1**: native patch, bytes-in-flight gate for pack-path ingests: budget
  (GOMAXPROCS-1) x 4 MiB (8 MiB here), FIFO, cost min(size, budget), held for the
  ingest (read, hash, write, pack finish) and released before the root commit; bodies
  that take the segment path or have size < 1 MiB bypass. No new errors (waits count as
  latency; the existing ingest-slot timeout still applies).
- **P2**: native patch, `runtime.Gosched()` after every 1 MiB of payload in the bulk
  ingest loop (pack path only), the pack writer's hash goroutine and the staged-pack
  verify workers.
- **Composite**: the arms that pass confirmation, composed in order of confirmed effect,
  each addition kept only if the composite still passes every guardrail.

Production source and defaults are unchanged; patches live in patches/ and are built in
disposable worktrees.

## 4. Scored cells (D0 unless noted; 5 s warm-up, 20 s measured, fixture F1 copied fresh,
page cache dropped, maintenance off unless noted; open-loop Poisson, latency from intended
arrival, -conc 256)

| cell | workload | rate/s |
|---|---|---|
| S1 | put_small:8,put_med:2 | 500 |
| S2 | F31 mix I (get_range:20,get_small:35,head:5,list:5,put_small:25,put_med:9,ingest:1, ingest 16 MiB mean) | 600 |
| S3 | mix I | 800 |
| S4 | mix I, maintenance all, interval 0, kicked every 1 s | 600 |
| S5 | put_med:1 | 60 |
| S6 | put_small:1 | 2000 |
| S7 | S1 under D1 | 500 |
| S8 | S5 under D1 | 60 |

Fixture F1: lab fill (4000 small 4-64 KiB, 48 large 8-32 MiB, 24 families x 6 versions,
384 MiB dead), txn units store, 340 packs, ~1.7 GB.

## 5. Metrics

Economics: per-class p50/p95/p99 from intended arrival, drops, errors, completed req/s,
server CPU s per GiB of PUT payload, device bytes written per payload byte, fsyncs and
dir syncs per PUT, store bytes at run end (and after gc+repack where noted).
Mechanism: Go run-queue latency share above 1 ms (runtime/metrics /sched/latencies),
GC pauses, per-site fsync time, root group size, segment commit time, writer_wait_ms.
Client health: arrival-to-send lag p99 must stay < 15 ms or the run is void and repeated.

**LS p99** = p99 of the pooled latency-sensitive classes (get_small, get_range, head,
list, put_small) from req.csv.

Primary metric per cell: S1-S4, S7: LS p99 and put_small p99. S5, S8: put_med p50 and
p99. S6: put_small p99 and fsyncs/PUT.

## 6. Correctness oracle (every scored run)

- f35load logs every PUT (key, body seed, size, start, end, status, ETag). After the run,
  against the live server, `-mode verify` regenerates each body, requires every
  acknowledged PUT's ETag to equal the body MD5, and GETs every written key, whose
  SHA-256 must equal an acknowledged PUT of that key not superseded by an acknowledged
  PUT that started after it was acknowledged. Any mismatch, GET error or bad ETag fails
  the run and the arm.
- Correctness runs (one per arm per cell family, and all final qualification runs) add
  an offline `zeros3 verify -deep` of the store after shutdown.
- Kill test: SIGKILL the server mid-load, reopen the store, run the oracle restricted to
  PUTs acknowledged before the kill, plus `verify -deep`.

## 7. Statistics and decision rules

- A/A: B vs B, 3 interleaved pairs per cell. Band(cell, metric) = max |relative delta|
  over the A/A pairs, floored at 10% for p95/p99 and 5% for p50, CPU/GiB and throughput.
- Screening: 1 interleaved pair (order ABBA across arms) per arm per cell. An arm is
  promoted if any primary metric improves beyond the band with no guardrail breach.
- Confirmation: 3 fresh interleaved pairs per promoted arm per cell (alternating order).
  A win = median relative delta beyond the band in the improving direction and all three
  pairs the same sign.
- Guardrails (any breach rejects the arm for that cell): oracle failure or any error;
  drops above B by more than the band; completed req/s below B by more than 2%; CPU s
  per GiB written worse by more than 5%; device bytes per payload byte worse by more
  than 5% (C2's seal cost is reported in full, see 8); store bytes at end worse by more
  than 2%; in S4, maintenance progress (bytes reclaimed + records copied per 20 s)
  below B by more than 10%. A non-primary class p99 worse beyond 2x band is a breach;
  worse beyond 1x band is recorded as a Pareto tradeoff.
- Mechanism is reported separately from economics: an arm can move the mechanism metric
  (run-queue delay, fsyncs/PUT) without an economic win, and that is reported as such.

## 8. Layout, footprint and maintenance checks

- C2 and the composite: store bytes at run end, then offline `gc` and `repack` and bytes
  again, and the segment seal count/bytes during the run.
- DF75 random-content footprint regression (txn units vs split after gc+repack, +6%):
  re-measured at the pin with DF75's own probe if it runs standalone, else with a
  random-content F35 fill, both publication modes.
- S4 reports which maintenance work runs per pass (repack bytes written, writer and
  reader wait) for B and each arm.

## 9. Held-out set (frozen now; run only after the composite is fixed; never tuned on)

- H1: get_small:40,get_range:10,head:5,put_tiny:20,put_small:15,put_med:8,put_big:2,
  -big-mib 24, -dupfrac 0.3, rate 500, seed 77, maintenance on, D0, fixture F1.
- H2: S1 workload under D1 at rate 450, seed 78.
- H3: put_small:8,put_med:2 at 500, seed 79, on the empty-store fixture F0 (bucket only).
Each held-out cell: 3 interleaved pairs, composite vs B, same rules and guardrails.

## 10. Proportionate testing

Focused unit/race tests for each patch (ordering, error propagation, cancellation, gate
accounting), the existing focused tests of the touched paths (ingest, segment, txn, pack
publication), `go vet`. No full root suite per experiment. One integrated qualification
of the final composite: build, vet, focused race set, F35 oracle + kill tests, and the
repository's documented quick lane if it runs in the time available.
