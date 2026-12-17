# DF43 frozen rules (committed before any holdout run; applied once)

Incumbent: `cc44a306` (DF42 close, engine `018bfc88`). Candidate: `a47959a2` (engine `bbe36af7`), built with its
own tests; the incumbent with its own (`zeros3_df39_test.go` and `zeros3_df38_econ_test.go`'s scale lane are the
workloads; the DF39 file is identical in both).
Driver `code/h43.sh` (arms interleaved per run, 3 repetitions, 4 vCPU, nothing else running), runner `code/run1.py`
(child user+sys CPU and ru_maxrss from wait4; phase walls and the outcome digest from the test log).
Workload: `TestDF39IntegratedProfile` (versioned text and random families, 4 overwrite rounds, gets, ranges,
serving optimizer, online maintenance, cold reopen + deep verify). Development used seeds 1, 2 and 7 (merge lab).

Fresh holdout inputs, never run before this commit: main lane seeds 4301, 4302, 4303 at scale 1 and 4304 at scale 2;
lane p1 (GOMAXPROCS=1) seed 4305; lane ml (GOMEMLIMIT=400MiB) seed 4306; merge lab seeds 4307 and 4308.

| rule | what | pass when |
|---|---|---|
| R1 exactness | every run of both arms; outcome digest; merge lab | all runs pass (reads exact, deep verify OK); per input the outcome digests are equal; every merge-lab row `exact=true` |
| R2 optimizer time | median optimize wall per main input, cand/inc | geomean <= 0.85 and every ratio <= 1.00 |
| R3 CPU | median child user+sys per main input | geomean <= 0.92 and every ratio <= 1.00 |
| R4 memory | median ru_maxrss per main input | geomean <= 0.95 and every ratio <= 1.05 |
| R5 other phases | median sum of non-optimize phase walls per main input | geomean <= 1.05 |
| R6 one core | lane p1 medians | optimize wall ratio <= 1.00 and maxrss ratio <= 1.05 |
| R7 soft limit | lane ml medians | CPU ratio <= 1.00 and maxrss ratio <= 1.05 (no collector thrash; the limit is honored by both) |
| R8 protected-set merge | merge lab rows (DF38 path replicated vs engine builder, same binary); E5 scale lane both binaries | geomean of df43/df38 time <= 0.50 and of allocation <= 0.50 over all rows; E5 1e6 row median merge3_ms and heap_mib cand/inc <= 0.50 |

Noise basis: dev repeats of the incumbent varied ~±8% in optimize wall and ~±7% in maxrss (raw/dev). A failed rule is
reported as failed, not re-run; a revised design would need a new freeze and fresh inputs.
