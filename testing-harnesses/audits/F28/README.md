# F28 whole-engine calibration and constrained selection (research)

Verdict: a bounded `calibrate -> plan -> apply` loop is worth building, but only for three decisions that the
data support: the raw-pack compression threshold, the chunk/manifest cache split under one memory budget, and
maintenance pacing under a CPU quota. A calibrated model matched or beat every search method on the held-out
workload at zero evaluations. Maintenance worker count is the wrong control under a quota; duty pacing worked in
an exploratory check that has no held-out confirmation.
Research only: nothing here is qualified for production (no qualification lanes were run).

Inputs: engine research/next 4074ce8c (DF80+DF81), go1.27.5, perf book c880e397229b. Host: 4 vCPU Xeon
2.1 GHz (sha_ni, avx512f), 15 GiB, ext4, kernel 6.18, cgroup v1. Rules, holdouts, prices, planner and harness
were frozen in commit 27c78fc3d before any evaluation run (FROZEN.md); the scoring scripts were written after
it from those rules, and the harness and planner files are byte-identical to the frozen ones. Labels: **measured** = timed on this host;
**modeled** = planner arithmetic from calibration; **simulated** = search methods replayed on measured surfaces.

## What was built (code/)
- `zeros3_f28calib_test.go` (tag f28lab): calibrator, schema `zeros3.calibration/v0`: hashes, CDC, DEFLATE/LZRC
  encode and decode per data class (fixed + slope with bootstrap CIs), memory copy and pointer chase, CPU scaling
  (USL fit), fsync/pread/store PUT/GET distributions, host, cgroup and fs identity, its own cost. Scratch dir only;
  refuses below 5% + 256 MiB free; evicts only its own pages (fadvise); no remote, no format change.
- `zeros3_f28run_test.go`, `zeros3_f28plan_test.go`: E1-E3 harness and the frozen planner rules.
- `f28plan/`: stdlib executable of the proposed `zeros3 plan` (hardware facts, workload facts, measured costs,
  constraints, legal actions with incumbent and knob, confidence, rollback); `plan.example.json`.
- `score_e1.py`, `score_e2.py`, `score_e3.py`, `summarize_calib.py`, `run_calib.sh`, `run_e3.sh`, `run_e3x.sh`.
- patches/: lab hook (threshold variable, used only for E1/E2) and a proposed native patch (below).

## Settings (raw/settings.tsv, 65 rows)
ID 7, DUR 5, OPS 3(+3), EXE 14(+3), CACHE 10, POL 8(+4), RSCH 4(+2), CRED 1. Only EXE, CACHE and POL rows are
planner outputs; ID/DUR/OPS are inputs; nothing changes format automatically. `rgDefaultModel` (B6 fit on old
codecs) is both a calibration target and part of the plan-cache producer identity.

## Calibration (measured; raw/calib, raw/calib_summary.tsv)
Cost: quick 4.2 s wall, 5.3 CPU-s, 232 MiB peak, 142 MB scratch writes; full 17 s, 20 CPU-s, 641 MiB.
Across 8 fresh processes per-byte slopes are stable (CV: sha256 0.73 ns/B 1.5%, CDC 0.36 ns/B 4.4%, deflate
text 13.2 ns/B 4.3%, inflate 2.0 ns/B 2.6%). Tails are not: fsync 4 KiB p99 CV 80%, warm store GET p99 CV 96%,
cold pread p50 CV 21%. Under CPU quotas 1.5/1.0/0.5 slopes hold, but short scaling bursts fit inside one CFS
period and report quota-0.5 capacity like quota 1.0, so a capacity probe must run for several periods. With 2
or 4 busy neighbours, md5 and pointer chase slow 2-5x: calibrate on a quiet host or record load with the result.

## E1 compression threshold (measured, train 5 + hold 5 reps; raw/e1)
Cost regret vs the best threshold, median (max). Default 0.25: storage 4.4% (7.3) train, 4.2% (5.6) hold;
balanced 1.9-2.1% train, 1.2-1.9% hold (A/A twins); latency infeasible in 10/10 reps (range p99 951 vs 291 us raw, CPU/op 351 vs 139 us).
Planner (modeled theta): storage 0.06% / 0.63%; balanced 0.85% / 0.69%; latency chose raw, feasible 3/5 train
and 4/5 hold. Its misses are A/A tail noise: two identical configs differ up to 10% (train) and 43% (hold) in p99.

## E2 compression x cache split under 32 MiB (measured surface, 80 configs x 3 reps x 2 sets; raw/e2)
Moving the 16 MiB manifest share to the chunk cache (16/16 -> 32/0) raised throughput 40% (train, raw) and 45%
(hold) and cut CPU/op 29-32%; the manifest cache added at most 8%. Compression at 0.25 halves bytes (265 -> 127
MiB) but costs 36-41% throughput at equal cache. Search methods (simulated, 500 seeds, hold regret median/p90):
- calibrated model, 0 evals: storage 0.00%, balanced 0.65%, latency 0.00%.
- model + local split search, 6 evals: 0.00/0.00, 0.65/2.1, 0.00/14.1%.
- random 24 evals: balanced 1.8/3.9, latency 14.1/29.9 (7% infeasible); coordinate 24: 4.0/4.1, 8.9/27.4.
- successive halving 24: balanced 2.0/4.6, latency 27.4% median, 28% infeasible.
- default-feasible 0.25:16-16: storage 0.64, balanced 4.0, latency infeasible. Exhaustive train oracle: 0%.
Caveat: hold A/A noise on CPU/op was 10-13%, so balanced-profile gaps under ~4% are inside noise; storage gaps
rest on bytes (0% A/A) and latency gaps on 9%+ steps.

## E3 maintenance under open-loop foreground (measured, 1500 GET/s + 50 PUT/s; train 3 + hold 3; raw/e3)
Workers 1..8 moved pass wall by at most 13% in any regime (2.1-2.9 s without quota). No quota: every plan met GET p99 <= 3x idle; offline default
w4 within 1%, serve default w2 within 0-3%, frozen auto (3 workers) within 3-6%. Quota 2.0: every plan with 2+
workers broke the SLO in all reps (p99 7.5-12 ms vs 1.5 ms idle); w1 passed 3/3 train, 0/3 hold; frozen auto 2/3, 1/3. Quota
1.0: nothing passed (p99 60-65 ms = CFS throttling of the whole process). Exploratory after hold (train only,
raw/e3x): one worker at 50% duty met the SLO 3/3 at quota 2 for 2x pass time; at quota 1 even 10% duty met it
1/3. E3 process CPU includes the foreground; E1/E2 maintenance CPU does not.

## E4 optimizer cost model (modeled only; not run)
rgDefaultModel prices decoded bytes at 6.4 ns/B, raw bytes at 1.8 and a record fetch at 128 us; this host
measures inflate 2.0-3.4 ns/B, sha256 0.73 and a cold record about 39 us. Absolute costs are 2-3x high, while the
decoded/raw ratio (3.6) sits inside the measured 2.7-4.6. Whether a re-fit changes chosen plans was not measured.

## Defects found
- Online maintenance has no threshold knob; offline repack has `-raw-min-benefit`. Latency users can only turn
  raw recompression off.
- `ZEROS3_PQ_WORKERS` default uses runtime.NumCPU, ignoring a cgroup quota (GOMAXPROCS honours it).
- Two maintenance worker defaults: min(GOMAXPROCS,8) offline vs GOMAXPROCS/2 serve; neither controls the tail
  under a quota, and serve's duty pacing default is unrestricted (0).
- Default manifest cache (32 MiB) is mostly idle on these workloads while the chunk cache is starved.
- Go sets GOMAXPROCS 2 under a 1-CPU quota (floor 2), so GOMAXPROCS-derived defaults overcount at quota < 2.

## Proposed interface and adoption order
Facts: calibration (versioned file beside, never inside, store metadata) + workload facts (stats, raw sampler,
cache hit counters). Plan: legal online/reopen actions only, each with incumbent, knob, predicted cost and
confidence; rollback restores incumbents. CLI sketch: `zeros3 calibrate [-full] -scratch DIR`, `zeros3 plan
-profile storage|balanced|latency [-calib F] [-memory-mib N]`, `zeros3 apply PLAN` (writes a serve flag file),
`zeros3 inspect`, `zeros3 rollback`. Order: (1) native patch below; (2) single cache budget with chunk-first
split; (3) quota-aware duty pacing for serve; (4) `calibrate` subcommand; (5) `plan`/`apply`; (6) rgModel re-fit.
Proposed native patch (patches/proposed-native-raw-min-benefit-and-pq-workers.patch): serve
`-maintenance-raw-min-benefit` (MaintOptions.RawMinBenefit) and PQ workers from GOMAXPROCS. It builds and passes
its new test and five DF72 raw-maintenance tests; it is research-only because fast, combined regression and
authority lanes were not run on it.

## Gaps
- One host, one filesystem, synthetic fixtures (192-265 MiB); no remote tiers, no long-horizon drift.
- E2 search methods are simulated on measured surfaces, not run live. Frozen auto worker rule failed under quota.
- E3x pacing and the f28plan pacing rule were chosen after hold and have no held-out confirmation.
- F29 cost/policy interfaces and F30 shared object/file/block were not touched.
- score_e2.py's coordinate search could loop forever when no unevaluated neighbour was left; I added a stop
  rule before scoring. E4 was not run.
