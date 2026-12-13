# MA2733: verification timing attribution with placebo and a toggle

Eight order-balanced blocks on each of two fixtures and two worker
counts. All 128 timed reports are byte-identical within each fixture.
For A/A, both labels run the same stock binary and environment. The
toggle arms use one diagnostic executable; ring-window coverage is
measured separately, with timing off for those runs.

| Fixture / workers | A/A wall median B/A | Ring on/off wall | Active ring windows |
|---|---:|---:|---:|
| libarchive / 1 | 0.997 | 0.991 | 0 |
| libarchive / 4 | 1.032 | 1.038 | 0 |
| unique / 1 | 1.040 | 0.990 | 0 |
| unique / 4 | 1.012 | 0.983 | 1 |

Individual same-executable serial libarchive pairs varied from
0.80× to 3.94×. The serial slowdown from MA2731 does not repeat with
the toggle, and even the faster four-worker libarchive result in
MA2731 cannot be a ring effect: that workload has no eligible windows.
The one coverage-positive lane is within placebo variation. Keep
the incumbent verifier; preserve the patch only for targeted
allocation work. The diagnostic is not a deployment substitute.
