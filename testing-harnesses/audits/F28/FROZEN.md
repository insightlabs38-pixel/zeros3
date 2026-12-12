# F28 frozen evaluation rules (committed before any evaluation run; pilots used the train set only)

Engine: research/next 4074ce8c plus one lab hook (patches/lab-hook-maint-raw-min-benefit.patch: the online
pass's raw-pack admission threshold becomes a variable; default unchanged). Harness: code/zeros3_f28*_test.go
(build tag f28lab). Host facts are recorded by every calibration; regimes are cgroup v1 CPU quotas.

## Data sets
- train: this toolchain's Go sources (go1.27.5 GOROOT/src) and tool binaries, mix "train", Zipf 1.1, 60% small
  GETs, seeds 1.. . Pilots (runs/pilot) used train only.
- hold (untouched until the confirmation runs below): text = the engine's own zeros3.go, binaries = go1.24.7
  tools (/usr/local/go/pkg/tool), mix "hold" (more binary/mix80/random), Zipf 0.9, 40% small GETs, seed 101.
  No hold run may change a planner rule, price, grid or search budget afterwards; reruns are reported.

## Prices and profiles (planner and scoring use the same)
$0.04 per CPU-hour, $0.08 per GiB-month of allocated store bytes. Profiles (reads per logical GiB-day, horizon):
storage 100 / 365 d; balanced 1e5 / 90 d; latency 1e7 / 30 d with a tail constraint.
Cost(config) = CPU$ x (maintenance CPU s + per-op CPU s x reads over the horizon) + storage$ x allocated GiB x months.

## E1 deferred-compression admission (TestF28Raw)
Grid: off, 0, 0.0625, 0.125, 0.25, def (= 0.25: the A/A twin), 0.375, 0.5, auto:storage, auto:balanced,
auto:latency (planner f28PlanRaw on the calibration of the same regime). Train 5 reps (units 4), hold 5 reps.
Reads: 400 warm 4 KiB ranges (per-op CPU priced) + whole reads (reported). Latency tail constraint: range p99
<= 1.5 x the same rep's "off" range p99. Metric: regret = cost / min feasible cost in the same rep - 1, per
profile; A/A noise = |def - 0.25| paired difference.

## E2 joint representation x memory decision and the search comparison (TestF28Cache)
Space: theta in {off, 0.0625, 0.25, 0.5} x (chunk, manifest) MiB in {0,4,8,16,24,32} x {0,4,8,16} with
chunk+manifest <= 32 (memory budget; namespace-page cache left at its default) = 80 configs, plus "default"
(32/32: violates the budget, reference only) and the A/A twin def:16-0 (= 0.25:16-0). Train surface 3 reps
(F28_OPS 30000, F28_SMALL 20000), hold surface 3 reps (Zipf 0.9, 40% small). Score = profile cost with per-op
CPU from the closed-loop stream; latency profile requires p99 <= 1.5 x the rep's best p99.
Methods (simulated on the measured train surface; one evaluation = one rep drawn at random; 500 seeds;
budgets 6, 12, 24 evaluations): default-feasible (0.25:16-16, 0 evals), random search, coordinate descent from
default-feasible, successive halving, calibrated model (theta from f28PlanRaw, cache split f28PlanCacheSplit,
0 evals), calibrated model + local refinement of the chunk/manifest split, exhaustive train oracle (all 80 x 3).
Each method's final choice is scored on the hold surface: regret vs the hold optimum, per profile.

## E3 maintenance workers under foreground load (TestF28FgBg)
Plans: none, w1d0, w2d0, w4d0, w8d0, w2d50, auto (f28PlanWorkers: capacity = cgroup quota else GOMAXPROCS, minus
foreground CPU observed for 1 s). Regimes: no quota (4 CPU), quota 2.0, quota 1.0. Fixture units 16 (192 x 1 MiB
raw). Open-loop foreground: 1500 4 KiB range GET/s (8 workers) + 50 PUT/s of 64 KiB; latency from scheduled
start, measured inside the maintenance window. SLO: GET p99 <= 3 x the same rep's "none" GET p99.
Objective: shortest maintenance wall among SLO-feasible plans. Incumbent defaults compared: offline
min(GOMAXPROCS,8) and serve GOMAXPROCS/2. Train 3 reps per regime, hold 3 reps per regime.

## E4 optimizer read-cost model (exploratory; no held-out claim)
Sensitivity of the representation-graph selection to rgModel coefficients (B6 default vs this host's calibrated
primitives) on a version family; reported as exploratory only.

## Calibration stability (done before this freeze; runs/calib)
8 fresh-process quick runs (A/A), 2 full, CPU quotas 1.5/1.0/0.5, 2 and 4 busy background processes, 512 MiB
memory cgroup. Stable = per-byte slope CV <= 5% over the A/A runs.
