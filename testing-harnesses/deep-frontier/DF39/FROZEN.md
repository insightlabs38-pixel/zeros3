# DF39 frozen rules (Phase C, integrated efficiency) — committed before any holdout run

Workload: `TestDF39IntegratedProfile` (zeros3_df39_test.go): versioned PUTs of 24·scale text-like and binary
families (4 KiB–3 MiB), 4 overwrite rounds, whole and range GETs, the serving optimizer, one online maintenance
pass, GETs, cold reopen + deep verify. Development used seeds 1 and 2 only.
Incumbent: engine of `2fad4a4d` (DF39 correctness work, before Phase C). Candidate: the Phase C engine.
Both are built with the same test file. Driver: `code/holdout.sh`, arms interleaved, 3 repetitions per input,
on an otherwise idle machine (no qualification, build or other benchmark running).

Holdout inputs (never run before this commit): seeds 101, 102, 103 at scale 1 and seed 104 at scale 2.

| rule | what | pass when |
|---|---|---|
| R1 exactness | every run of both arms | the test passes (all reads exact, deep verify OK) |
| R2 same outcome | optimizer result | per input the candidate's outcome digest equals the incumbent's, and final store bytes differ by < 0.1% |
| R3 optimizer time | median `optimize` wall per input, candidate/incumbent | geometric mean of the 4 ratios ≤ 0.90 and no ratio > 1.00 |
| R4 integrated time | median sum of all phase walls per input | geometric mean ≤ 0.95 and no ratio > 1.02 |
| R5 memory | peak RSS (VmHWM after optimize), median per input | every ratio ≤ 1.05 |
| R6 other phases | put+overwrite+get+range+maintain+get-after+reopen-verify, median per input | geometric mean ≤ 1.05 |

The rules are applied once to the holdout; a failure is reported as such, not re-run.
