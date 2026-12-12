# MA1978: Same-binary calibration for whole-region timings

Use the exact same stock DF79 executable on both arms, same
uncached release stores, six fresh paired replays per family.
All canonical graph, feature and encode results equal MA1967.

| Family | Same-binary paired CPU ratio range | Same-binary extraction ratio range |
|---|---:|---:|
| curl | 0.76–1.14 | 0.42–1.17 |
| nginx | 0.75–1.85 | 0.83–2.32 |

Even unchanged code shows variation comparable to much of the
A/B trace. The strongest A/B curl outlier exceeds this short
A/A range, so this is not a proof all differences are noise.
It is a reason not to infer a whole-graph speedup or a robust
regression from the current fixture. Exact graph parity and
separately isolated phase evidence remain valid.
