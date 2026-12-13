# F31: whole-engine scalability and resource architecture

**Verdict: VERDICT_TBD.** Pin `research/next` 7359d680a (DF88_COMPLETE; still the latest completed engine at close).
One 4-vCPU / 15 GiB Firecracker guest, cgroup v1, Go 1.27.5, perf book c880e397. Every number is **measured** on
this guest unless marked *inferred*; medians of 3 seeds, 40 s open-loop load after a 5 s warm-up.

## Question and method
Do ZeroS3's independently sized budgets and pools need a shared admission and ownership layer? I mapped every
memory budget and worker pool (`raw/resource_map.md`), built two native prototypes that connect several consumers,
froze rules before every scored family (`FROZEN.md` 8cb335042 before 126 training runs; training verdicts and
`FROZEN_POSTHOC.md` 79cb1a757 before held-out and post-hoc runs; PLIM addendum fa03a1758; `FROZEN_SYNC.md` 240a98b8c).
Rig: server in a cgroup on CPUs 0-2 (optional 1.5-CPU quota; optional 400 MiB limit with GOMEMLIMIT 320 MiB),
Poisson loader on CPU 3 timing from intended arrival, fresh copy of a 1.9 GiB mixed fixture per run, page cache
dropped, 100 ms sampler (runtime/metrics, rusage, cgroup, PSI, cache counters). Mechanisms taken from reading:
admit by measured queueing delay (SEDA, Breakwater), never delay mandatory work (SILK), ghost lists for marginal
hits per byte (Memshare, Cliffhanger); kernel PSI docs warned that memory PSI counts page-cache reclaim. F28 found
worker count the wrong control under a quota and the manifest cache mostly idle; both reproduce here.

## What the engine has today (code-read, then measured)
About 20 memory consumers size themselves (chunk and manifest caches 32 MiB each, optimizer windows min(384 MiB,
lim/4), planning sources 4x the largest object in [48,160] MiB, verify reuse min(64 MiB, lim/8), ...); three read
GOMEMLIMIT and the planning-source cache does not. Worker pools (maintenance min(GOMAXPROCS,8), verify alike,
optimizer min(GOMAXPROCS,4), serve GOMAXPROCS/2) read no quota, throttling or scheduler latency; the only shared
signal is a request counter (fgGate). An optimize slice lifts live heap 70 -> 240 MiB (planning sources 73 MiB)
and RSS to 524 MiB; deep verify takes about 2.3 cores and pushes foreground data out of the read caches.

## Native experiments (`patches/f31-research-prototypes*.diff`, research-only; tests in `code/zeros3_f31_test.go`)
1. **GOV, background CPU governor** over maintenance, verify and optimize pricing: per-item `bgAdmit(class)` token,
   AIMD cap from window scheduler-latency p99 > 1 ms or CFS throttling, ceiling effective CPUs - 1 while requests
   arrive, 200 ms bounded wait then forced admission. Overhead 93 us per 50 ms tick; 0-6 forced admissions a run.
2. **MEM2, shared byte ledger** over chunk cache, manifest cache, optimizer window pools and planning caches:
   owned / borrowed / constructing / cached / retired bytes, ghost tables, shares moved by marginal hits per MiB,
   floor nominal/4, 4x lending while Go memory < 0.6 lim, Go memory > 0.9 lim or PSI scales all down. 70 us per
   100 ms tick. Tests: bounds under barriers, no double counting under stress, nothing retained after close.
3. Post-hoc **MEM3** (MEM2 without lending or share moves) and **PLIM** (one function: planning sources <= lim/8).

## Results (ratios to the incumbent INC in the same cell; Pareto tables with nondominated arms `raw/pareto.md`)
A/A spread on read p99 is 12% (3 vs 3 runs); one run's p99 varies up to 2x, so 3-seed medians are the unit.
| arm | where it helps | what it costs | frozen verdict |
|---|---|---|---|
| GOV | deep verify under 1.5-CPU quota: read p99 0.81 (W), 0.82 (H); opt under quota on H 0.73 | verify 1.33-1.64x slower; maint/opt neutral to 1.11 | not a candidate (1 of 6 cells) |
| MEM2 | MT-300 opt: live heap 0.59, read p99 1.05; held-out H: p99 0.64, live 0.73, drops 2 vs 132 | no-limit RSS 709 vs 524 MiB; MT-300 maint p99 1.20 (one seed 348 ms), verify live 1.51 | bounds pass, held-out confirmed, **trade-off** |
| MEM3 (post-hoc, no lending) | MT-300 opt live 0.57; no footprint growth without a limit (RSS 492 vs 524) | MT-300 maint p99 1.27; held-out drops 334 vs 132 | trade-off |
| PLIM (post-hoc, one function) | MT-300 opt live 0.62, p99 0.93, slice 0.91 | held-out live only 0.87 (bound 0.80) | training pass, held-out fail |
| knobs KW1/KAD/KDU | quota maint p99 0.71-0.81 | other cells +4-11%, or maint progress 0.66-0.75 | trade-offs |
Why MEM2/MEM3 hurt maintenance under the limit (in the samples): PSI memory fires 13-32 ticks a run from
page-cache reclaim, not Go-heap pressure; the ledger then shrinks Go caches, misses rise, and the cuts line up with
200-480 ms read stalls. Lending is low value: 127 MiB of chunk cache (4x) raised its hit rate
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
Medians of 2 seeds; drops start at 900 (37) and reach 3316 of 48k at 1200. Below the knee goroutines, fds and
threads stay flat; past it they track queueing. There CPU stays under 2.5 of 3 cores while scheduler-latency p99
is 40-170 ms and the server writes 6-8 GB per 40 s: *inferred*, write I/O rather than CPU sets the knee.

## One store or several (same 600 req/s total; N processes, own fixture copy each; `raw/multi.jsonl`)
| stores | read p99 ms (none / maint) | CPU core-s per 40 s (none / maint) | RSS sum MiB (maint) | maint reclaim MiB/s |
|---|---|---|---|---|
| 1 | 42 / 65 | 54 / 87 | 278 | 33 |
| 2 | 32 / 52 | 57 / 106 | 404 | 54 |
| 4 | 53 (26, 79) / 58 | 60 / 115 | 750 | 68 |
Each extra store costs about 150 MiB RSS (no shared caches); splitting lowers read p99 (one N=4 seed is an
outlier). Four maintenance loops add 1.7x the background CPU of one but reclaim 2.1x the bytes over 4x the data
(25 -> 20 ms CPU per reclaimed MiB): per-store pacing scales here, so no cross-store controller is recommended.

