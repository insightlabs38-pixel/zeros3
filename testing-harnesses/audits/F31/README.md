# F31: whole-engine scalability and resource architecture

**Verdict: VERDICT_TBD.** Pin `research/next` 7359d680a (DF88_COMPLETE; still the latest completed engine at close).
One 4-vCPU / 15 GiB Firecracker guest, cgroup v1, Go 1.27.5. Perf-book revision c880e397. All numbers below are
**measured** on this guest unless marked *inferred*; medians of 3 seeds, 40 s open-loop load after 5 s warm-up.

## Question and method
Do ZeroS3's independently sized budgets and pools need a shared admission/ownership layer? I mapped every
memory budget and worker pool (`raw/resource_map.md`), built two native prototypes connecting several consumers,
froze decision rules (`FROZEN.md`, commit 8cb335042) before 126 scored training runs, wrote the training
verdicts (`raw/verdicts_training.md`, commit 79cb1a757) before a held-out workload shift, and froze two
post-hoc variants (`FROZEN_POSTHOC.md`, commits 79cb1a757 and fa03a1758) before running them.
Rig: server in a cgroup on CPUs 0-2 (optional 1.5-CPU quota, optional 400 MiB memory limit + GOMEMLIMIT 320 MiB),
open-loop Poisson loader on CPU 3 with latency from intended arrival (no coordinated omission), fresh copy of a
1.9 GiB mixed fixture per run, page cache dropped, 100 ms sampler (runtime/metrics, rusage, cgroup, PSI, caches).
Reading that changed the design: SEDA and Breakwater (admit by measured queueing delay, not counts: the governor
uses scheduler-latency p99 and CFS throttling, not request counts); SILK (never delay mandatory work: commit,
proofs and ingest are not gated); Memshare/Cliffhanger (ghost lists to estimate marginal hits per byte); kernel
PSI docs (under a memory cgroup, PSI also counts page-cache reclaim: this turned out to matter). HATS (FAST '26)
and The Tail at Store were read; no mechanism was taken from them.

## What the engine has today (code-read, then measured)
About 20 memory consumers each size themselves (chunk cache 32 MiB, manifest cache 32 MiB, optimizer windows
min(384 MiB, lim/4), planning sources 4x largest object in [48,160] MiB, verify reuse min(64 MiB, lim/8), ...);
only three read GOMEMLIMIT, and the optimizer's planning-source cache does not. Worker pools (maintenance
min(GOMAXPROCS,8), verify = maintenance, optimizer min(GOMAXPROCS,4), serve GOMAXPROCS/2, slotGate 4/CPU) read
no CPU quota, throttling or scheduler latency; the only cross-subsystem signal is a request counter (fgGate).
Measured costs: an optimize slice lifts live heap ~70 -> 240 MiB (planning sources 73 MiB, chunk-cache copies
32 MiB, run buffers 23 MiB) and RSS to 524 MiB without a limit; deep verify takes ~2.3 cores and the read
caches; the single-store knee is between 600 and 900 req/s on 3 CPUs.

## Native experiments (patches/f31-research-prototypes.diff, research-only)
1. **GOV, background CPU governor** across maintenance (graph mark, reps, reachability, staging), verify (chunk
   checks, whole-body reads, deep bodies) and optimize pricing: per-item `bgAdmit(class)` token, AIMD cap from
   window sched-latency p99 > 1 ms or CFS throttling (two bad windows halve, +1 per 200 ms calm), ceiling
   floor(effective CPUs)-1 while requests arrive, bounded wait 200 ms then forced admission (starvation bound).
   Overhead: median 93 us per 50 ms tick (0.2% of a core); forced admissions 0-6 per run.
2. **MEM2, shared byte ledger** over chunk cache, manifest cache, optimizer window pools and planning-source
   caches: owned/borrowed/constructing/cached/retired bytes, ghost tables for marginal hits per MiB, shares moved
   by marginal benefit, floors nominal/4, hard caps 4x nominal (lending) while Go memory < 0.6 lim, pressure
   (Go memory > 0.9 lim or PSI memory) scales everything down. Overhead: median 70 us per 100 ms tick.
   Tests: barrier/bound, stress accounting (no double count), lifecycle (no idle retention after close),
   ghost/shrink, plan-cache pressure, no-lending; targeted race run passes.

## Results (ratios to the incumbent INC in the same cell; full Pareto tables `raw/pareto.md`)
A/A spread on read p99: 12% (3 vs 3 runs); single-run p99 varies up to 2x, so 3-seed medians are the unit.
| arm | where it helps | what it costs | frozen verdict |
|---|---|---|---|
| GOV | deep verify under 1.5-CPU quota: read p99 0.81 (W), 0.82 (H); opt under quota on H 0.73 | verify 1.33-1.64x slower; maint/opt neutral to 1.11 | not a candidate (1 of 6 cells) |
| MEM2 | MT-300 opt: live heap 0.59, read p99 1.05; held-out H: p99 0.64, live 0.73, drops 2 vs 132 | no-limit RSS 709 vs 524 MiB; MT-300 maint p99 1.20 (one seed 348 ms), verify live 1.51 | bounds pass, held-out confirmed, **trade-off** |
| MEM3 (post-hoc, no lending) | MT-300 opt live 0.57; no footprint growth without a limit (RSS 492 vs 524) | MT-300 maint p99 1.27; held-out drops 334 vs 132 | trade-off |
| PLIM (post-hoc, one function) | MT-300 opt live 0.62, p99 0.93, slice 0.91 | held-out live only 0.87 (bound 0.80) | training pass, held-out fail |
| knobs KW1/KAD/KDU | quota maint p99 0.71-0.81 | other cells +4-11%, or maint progress 0.66-0.75 | trade-offs |
Why MEM2/MEM3 hurt maintenance under the limit (measured in samples): PSI memory fires 13-32 ticks per run from
page-cache reclaim against the 400 MiB cgroup, not Go-heap pressure; shrinking Go caches then adds misses, and
cuts line up with 200-480 ms read stalls. Lending is low value: 127 MiB of chunk cache (4x) raised its hit rate
0.04 -> 0.14 with no read-p99 change; the manifest cache never used more than 2.4 MiB of its 32 MiB or had a ghost hit.
Held-out mix H at 600 req/s overloaded every arm (~60% of requests dropped); those two cells carry no verdict.

## Scale (single store, INC, no background; `raw/results.jsonl` runs SC_*)
| req/s | read p50 / p99 ms | CPU cores | goroutines | threads | fds | RSS MiB |
|---|---|---|---|---|---|---|
| 100 | 1.7 / 16 | 0.27 | 29 | 13 | 78 | 138 |
| 300 | 1.6 / 23 | 0.66 | 74 | 96 | 109 | 227 |
| 600 | 1.9 / 32 | 1.31 | 76 | 24 | 115 | 185 |
| 900 | 4.0 / 129 | 1.91 | 331 | 145 | 321 | 333 |
| 1200 | 32.1 / 236 | 2.39 | 417 | 174 | 373 | 402 |
Medians of 2 seeds (threads vary with blocking syscalls: one 300 req/s seed peaked at 177). Drops start at 900
(37) and reach 3316 of 48k at 1200. Past the knee scheduler-latency p99 is 40-170 ms while CPU stays under 2.5 of
3 cores and the server writes 6-8 GB per 40 s; *inferred*: write I/O, not CPU, sets the knee on this guest.
Goroutines, fds and threads grow with queueing, not with request rate below the knee (no leak at any rate).

## One store or several (same 600 req/s total; N processes, own fixture copy each; `raw/multi.jsonl`)
| stores | read p99 ms (none / maint) | CPU core-s per 40 s (none / maint) | RSS sum MiB (maint) | maint reclaim MiB/s |
|---|---|---|---|---|
| 1 | 42 / 65 | 54 / 87 | 278 | 33 |
| 2 | 32 / 52 | 57 / 106 | 404 | 54 |
| 4 | 53 (26, 79) / 58 | 60 / 115 | 750 | 68 |
Each extra store costs about 150 MiB RSS (no shared caches) and splitting lowers read p99 (less contention per
process; one N=4 seed is an outlier). Four independent maintenance loops add 1.7x the background CPU of one but
reclaim 2.1x the bytes over 4x the data: background CPU per reclaimed MiB falls from 25 to 20 ms. Per-store pacing already scales here,
so nothing on this guest calls for a cross-store controller (multi-host and shared-disk contention untested).

## Ranked adoption path
ADOPT_TBD

## Interfaces and constraints for F32 / F33
IFACE_TBD

## Negative results and limits
LIMITS_TBD

## Reproduce
REPRO_TBD
