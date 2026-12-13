# MA2731: parallel verification read ring in isolation

Outcome: **not selected**. Compare the sealed MA2705 stock engine to the
same source with only the worker-side shared-read ring. No planner change;
the serial verifier cannot execute the new ring. The 72 actual CLI runs
produced exact report digests per fixture. Focus and race receipts include
healthy and changed-storage verification. Fixture, build and gate details
are in DECISION.md and run.sh.

| Fixture / workers | Wall ratio | CPU ratio |
|---|---:|---:|
| CMake / 1 | 0.902 | 0.910 |
| CMake / 4 | 0.989 | 1.014 |
| libarchive / 1 | 1.093 | 1.104 |
| libarchive / 4 | 0.870 | 0.892 |
| unique / 1 | 1.069 | 1.072 |
| unique / 4 | 1.026 | 1.013 |

Ratios are paired medians. The new libarchive serial lane failed both
predeclared gates (five of six slower), although its control flow never
uses the ring. This is a deployed-binary result, not evidence of a
serial ring cost. MA2733 compares identical-executable placebo arms
and a runtime toggle to separate repeatability from contribution.
