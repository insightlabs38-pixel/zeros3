# F31: whole-engine scalability and resource architecture

**Verdict: F31_COMPLETE (research).** Build no central resource controller: a shared CPU governor and a lending byte
ledger each won some cells and cost others; adopt one per-store DF94 patch and test two seams next. Pin `research/next`
7359d680a (DF88_COMPLETE). 690e79c4d (DF89+DF90) completed at 09:43Z, after training began: every number stays on the
pin; the patch is rebased onto it (`patches/*.690e79c4d.diff`, fast and affected lanes pass). 4-vCPU / 15 GiB guest,
cgroup v1, Go 1.27.5; all **measured** unless *inferred*; medians of 3 seeds, 40 s open-loop load after 5 s warm-up.

## Question and method
Do independently sized budgets and pools need a shared admission and ownership layer? I mapped them
(`raw/resource_map.md`), built native prototypes over several consumers and froze rules before each scored family:
`FROZEN.md` 8cb335042 (126 training runs), `FROZEN_POSTHOC.md` 79cb1a757 and fa03a1758, `FROZEN_SYNC.md` 240a98b8c.
Rig: server on CPUs 0-2 (optional 1.5-CPU quota, or 400 MiB limit + GOMEMLIMIT 320 MiB), Poisson loader on CPU 3
timed from intended arrival, fresh 1.9 GiB fixture copy per run, 100 ms sampler. Reading: admit by queueing delay
(SEDA, Breakwater), never delay mandatory work (SILK), ghosts for hits per byte (Memshare); PSI counts page cache.

## What the engine has today (code-read, then measured)
About 20 memory consumers size themselves (caches 32 MiB, optimizer windows min(384 MiB, lim/4), planning sources 4x
the largest object in [48,160] MiB, ...); three read GOMEMLIMIT, not the planning-source cache. Worker pools read no
quota or latency, and the only shared signal is a request counter. An optimize slice lifts live heap 70 -> 240 MiB
(planning sources 73 MiB); deep verify takes about 2.3 cores and pushes data out of the read caches.

## Native experiments (`patches/f31-research-prototypes*.diff`, research-only; tests in `code/zeros3_f31_test.go`)
1. **GOV, background CPU governor** over maintenance, verify and optimize pricing: per-item `bgAdmit(class)` token,
   AIMD cap from window scheduler-latency p99 > 1 ms or CFS throttling, ceiling effective CPUs - 1 while requests
   arrive, 200 ms wait then forced admission (0-6 a run); 93 us per 50 ms tick. Tests: barrier, bound, lifecycle.
2. **MEM2, shared byte ledger** over chunk cache, manifest cache, optimizer window pools and planning caches:
   owned/borrowed/constructing/cached/retired bytes, ghost tables, shares moved by marginal hits per MiB, floor
   nominal/4, 4x lending while Go memory < 0.6 lim; Go memory > 0.9 lim or PSI scales all down. 70 us per 100 ms
   tick. Tests: ghosts and shrink, no-fit bytes refused, nothing left after detach, planning floor and restore.

## Results (ratio to INC in the same cell; A/A read-p99 spread 12%; Pareto tables `raw/pareto.md`)
| arm | where it helps | what it costs | frozen verdict |
|---|---|---|---|
| GOV | deep verify under 1.5-CPU quota: read p99 0.81 (W), 0.82 (H); opt under quota on H 0.73 | verify 1.33-1.64x slower; maint/opt neutral to 1.11 | not a candidate (1 of 6 cells) |
| MEM2 | MT-300 opt: live heap 0.59, read p99 1.05; held-out H: p99 0.64, live 0.73, drops 2 vs 132 | no-limit RSS 709 vs 524 MiB; MT-300 maint p99 1.20 (one seed 348 ms), verify live 1.51 | bounds pass, held-out confirmed, **trade-off** |
| MEM3 (post-hoc, no lending) | MT-300 opt live 0.57; no footprint growth without a limit (RSS 492 vs 524) | MT-300 maint p99 1.27; held-out drops 334 vs 132 | trade-off |
| PLIM (post-hoc, one function) | MT-300 opt live 0.62, p99 0.93, slice 0.91 | held-out live only 0.87 (bound 0.80) | training pass, held-out fail |
| knobs KW1/KAD/KDU | quota maint p99 0.71-0.81 | other cells +4-11%, or maint progress 0.66-0.75 | trade-offs |

Why MEM2/MEM3 hurt maintenance under the limit: memory PSI fires 13-32 ticks a run from page-cache reclaim, the
ledger shrinks Go caches, misses rise and the cuts line up with 200-480 ms read stalls. Lending is low value: 4x chunk
cache (127 MiB) lifted its hit rate 0.04 -> 0.14 with no read-p99 change; the manifest cache never held over 2.4 MiB.

## Scale (single store, INC, no background; `raw/results.jsonl` runs SC_*)
| req/s | read p50 / p99 ms | CPU cores | goroutines | threads | fds | RSS MiB |
|---|---|---|---|---|---|---|
| 100 | 1.7 / 16 | 0.27 | 29 | 13 | 78 | 138 |
| 300 | 1.6 / 23 | 0.66 | 74 | 96 | 109 | 227 |
| 600 | 1.9 / 32 | 1.31 | 76 | 24 | 115 | 185 |
| 900 | 4.0 / 129 | 1.91 | 331 | 145 | 321 | 333 |
| 1200 | 32.1 / 236 | 2.39 | 417 | 174 | 373 | 402 |

Medians of 2 seeds; drops 37 at 900, 3316 of 48k at 1200. Goroutines, fds and threads track queueing, not rate.
Past the knee CPU stays under 2.5 of 3 cores while the server writes 6-8 GB per 40 s: *inferred*, write I/O sets it.

## One store or several (same 600 req/s total; N processes, own fixture copy each; `raw/multi.jsonl`)
| stores | read p99 ms (none / maint) | CPU core-s per 40 s (none / maint) | RSS sum MiB (maint) | maint reclaim MiB/s |
|---|---|---|---|---|
| 1 | 42 / 65 | 54 / 87 | 278 | 33 |
| 2 | 32 / 52 | 57 / 106 | 404 | 54 |
| 4 | 53 (26, 79) / 58 | 60 / 115 | 750 | 68 |

Each extra store costs about 150 MiB RSS; splitting lowers read p99. Four maintenance loops use 1.7x one loop's
background CPU but reclaim 2.1x the bytes (25 -> 20 ms per MiB): per-store pacing scales, so no cross-store controller.

## Write path and sync (`FROZEN_SYNC.md`, `raw/verdicts_sync.md`; R3-300, write-heavier mix I, 3 seeds)
All 41 engine fsync sites were counted and timed. An acknowledged write costs about 1.5 fsyncs in every arm and
directory-fsync coalescing shares only 0.3-3.5% of rounds; fsync time is 0.22 s/s, 0.54 with maintenance, which
lifts small-PUT p99 49 -> 490 ms (1.13x on lighter mix W), a disk path a CPU governor cannot see. CAS knobs (sync
workers 1 or 16, 32 MiB batch): frozen verdict **no gain** in grouping (0.98-1.01x); the pre-written fallback does
not follow, as they act inside one request (cross-request grouping untested). 32 MiB under maintenance: put p99 0.64x.

## Ranked adoption path for DF94+ (ownership and admission seams; none duplicates DF92-93 per-operation work)
1. **Adopt: planning sources follow GOMEMLIMIT** (`patches/df94-plan-source-limit.diff`, 3 call sites, test
   `patches/zeros3_df94_plansrc_test.go`: identical plans with and without a limit). Lanes once on the frozen pin
   tree (`raw/lanes/`): fast and affected pass; authority native 109/109, retired lane 2171 pass, 1 fail: TestDF88Body-
   ProofsWithinBudget needs two bodies in flight and fails under load on the pin too (12/60 vs 15/60 patched):
   not production-ready until that test is fixed and the lane re-run.
2. **Next DF, experimental: per-store byte accounts without lending**, shrinking on Go memory only (not PSI), with
   the manifest cache's share moved to the chunk cache (F28 E2; here it never held over 2.4 MiB).
3. **Next DF, experimental: maintenance paced by write pressure** (fsync latency or bytes in flight), not CPU only.
4. **Option, not default:** GOV-style admission for deep verify under a quota (p99 0.81-0.82, verify slower).
5. **Rejected:** byte lending, one CPU governor for all background work, worker-count knobs, cross-store control.

## Interfaces and constraints for F32 / F33
- **Byte accounts:** a representation or recovery cache registers `{nominal, floor, hard}` from GOMEMLIMIT (lim/8),
  reports owned/borrowed/constructing/cached/retired bytes, serves no-fit items uncached, is zero after detach.
- **CPU:** optional background work takes `bgAdmit(class)` per item with a bounded wait; commits, proofs, ingest and
  recovery replay never wait on it. Defaults follow effective CPUs; shrink on Go memory, never on memory PSI.
- **Commit:** new roots or recovery records join the existing publication unit (one fsync set per unit); no
  per-item fsyncs. A shared commit admission is neither shown nor ruled out (about 1.5 fsyncs per write today).

## Negative results and limits
One guest, one local disk: no multi-host, remote-link, locality or shared-disk results; multi-store is N processes
with N fixture copies. rgWinPool was never exercised. Held-out H at 600 req/s overloaded every arm (~60% dropped; not
piloted): no verdict there. DF89 rewrote the maintenance reachability mark, so maintenance costs may differ on
690e79c4d (*inferred*). Builds overlapped scored runs 08:48-08:54 and 10:15-10:23 UTC (`raw/host_overlap.txt`).
**Reproduce:** `code/run1.sh` (env in its header), `code/queue*.sh < code/plan_*.txt`, `runmulti.sh`, `anal.py`, `verdict.py`,
`syncverdict.py`, `pareto.py`; `go build -tags f31lab` on pin + `raw/binaries.txt` patches; `validate.sh fast authority`.
