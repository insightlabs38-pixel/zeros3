# MA3252: The exact Stats patch behaves differently by CLI workload

Use the already attested MA3242 stock/candidate binaries on
persisted stores: 2,049 current objects with repeated payloads
and 8,193 with distinct payloads. Nine fresh processes per arm
and each query scope; all 216 measured JSON outputs were byte
identical and stderr was empty. Rotation includes a duplicate
stock arm. CPU is user plus system; wall includes process launch;
the operating-system caches weren't deliberately cleared.

| Store / scope | CPU ms A / patched / A | Wall ms A / patched / A |
| --- | ---: | ---: |
| 2,049 / global | 27.98 / 27.90 / 30.14 | 23.20 / 22.23 / 26.07 |
| 2,049 / bucket | 21.92 / 23.96 / 23.02 | 18.58 / 19.20 / 18.98 |
| 2,049 / prefix | 23.34 / 23.85 / 24.48 | 18.74 / 19.66 / 19.31 |
| 2,049 / absent key | 23.04 / 22.79 / 21.18 | 18.85 / 18.08 / 17.67 |
| 8,193 / global | 69.77 / 68.88 / 70.75 | 57.77 / 56.25 / 57.07 |
| 8,193 / bucket | 81.93 / 74.75 / 83.99 | 65.55 / 60.00 / 68.80 |
| 8,193 / prefix | 83.08 / 72.49 / 78.53 | 65.60 / 59.22 / 65.70 |
| 8,193 / absent key | 74.40 / 72.02 / 75.48 | 61.40 / 58.89 / 62.60 |

In the larger fixture, the patch beat both stock controls on
7/9 bucket and 8/9 prefix CPU comparisons. Global gains were
small; the smaller fixture does not support a speed claim.
Reported process peak RSS medians are modestly lower but this
does not isolate retained heap. The fixtures differ in dedup
structure; no scaling claim across them. Reproduce with
`bash ma3252/run.sh`. There is no new engine patch.
