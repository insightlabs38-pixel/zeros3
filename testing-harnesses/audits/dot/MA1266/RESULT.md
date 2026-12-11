# MA1266: a real scan reproduced the size-class retention tradeoff

**Outcome: don't make MA1236's multi-class reuse the unqualified default.**
Run ordinary real pack windows with a separate-process authenticated
loopback origin. Each arm performs 88 exact physical scans across
alternating short, medium and wide cohorts, with the same active charge.
Four crossed pairs each at normal GC and at an automatic-GC-disabled
attribution setting. All 1,408 physical SHA proofs pass with exactly
112 GETs and 175,125,906 returned origin bytes per arm.

| Normal GC, client median | Stock | Clipped buffers |
|---|---:|---:|
| Peak active payload slabs | 64 MiB | 56 MiB |
| Heap above starting point after the first idle GC | 68.2 MiB | 88.2 MiB |
| Allocated bytes over the run | 74.8 MiB | 124.9 MiB |
| Automatic GC count before idle measurement | 5 | 9 |

Active slabs were smaller in all pairs; extra idle heap and allocation
replicated with normal GC. Disabling automatic GC preserved the same
direction. A second forced idle GC returned both arms near baseline.
This is transient client-process retention, not an RSS leak claim.
Evaluate a smaller class policy or reusing existing full-size buffers
before allocating a new class; do not adopt a permanent cap simply
because it bounds the first idle collection.
