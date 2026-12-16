# MA4070: materializing v1 programs once lowers tensor allocations

Arms interleaved over four ordinary rounds, exact for all current
and proposed plan fields under measurement, unchanged journal bytes
on dry runs, and identical emitted/decoded 300 KiB and 2 MiB frames under both
ordinary and the race detector.

| Workload | Stock allocation | Exact construction | Stock median | Candidate median | Candidate wins |
|---|---:|---:|---:|---:|---:|
| Tensor history | 1,019,193,844 B | 957,867,440 B | 1.636 s | 1.483 s | 3/4 |
| Mixed history | 144,968,192 B | 144,278,448 B | 0.307 s | 0.348 s | 2/4 |

Independent of MA4068's final frame envelope and residual lane sizing.
This saves 61.3 MB on the tensor planner, but the mixed timing does not
support unconditional selection. Test a bounded literal-share gate on
genuine checkpoint bytes and non-model controls in MA4094 before
choosing whether to preserve a clean version. Source, encoded format,
and verification semantics are unchanged in this experiment.
