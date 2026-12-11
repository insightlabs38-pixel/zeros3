# MA1628: segment batch sizing refactor held

DF73/74 base `6a060cad098a2347326645d02fff33bf072a0d93`.
Trial: measure request payload bytes once before queueing,
preserve the existing format-neutral queue cap, and allocate
the digest array once when a batch exceeds stack capacity.
No change to flushes, checksums, record admission or format.

384 signed PUTs and 48 exact reopened ranges per arm. Four
repetitions per arm, 24 requests per cell, with 640 KiB fresh
or shared bodies. The normal single-barrier control passed.

| Clients/raw body sharing | Baseline / trial CPU per cell | Baseline / trial allocation |
|---|---:|---:|
| 1, fresh | 69.62 / 74.07 ms | 28.84 / 28.58 MB |
| 1, shared | 52.70 / 54.30 ms | 6.52 / 5.99 MB |
| 8, fresh | 70.88 / 63.97 ms | 34.21 / 34.19 MB |
| 8, shared | 50.28 / 54.87 ms | 10.02 / 9.96 MB |

Medians only: concurrent transaction grouping differed between
arms. The eight-client fresh improvement is not enough to
attribute a general win, with modest regressions in the other
CPU medians. Hold the production change. If revisited, isolate
queue lock time and the >64-record spill in a paired benchmark
before changing the publication path.
