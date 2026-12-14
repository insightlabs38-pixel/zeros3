# MA3274: Natural duplicate body-piece reads are concentrated

The [MA3270 trial](../ma3270/README.md) proved eight simultaneous
proofs can share one successful storage read with per-reader full
body SHA verification. Here the same trial is tested without any
artificial overlap barrier or I/O delay, using real stored shared
pins, disjoint pins and a migrated delta history. Both lanes matched
all full-body results across 36 exact arm receipts (8 proofs each).

| 2 MiB pass budget, 4 workers | Stock A / share / stock A storage calls |
| --- | ---: |
| Shared pins, ordinary | 31 / 24 / 36 |
| Shared pins, race | 32 / 24 / 34 |
| Migrated graph, ordinary | 109 / 109 / 109 |
| Migrated graph, race | 109 / 93 / 109 |

Shared-pin claimed payload fell to 557,056 B from 786,432 and
950,272 B in ordinary controls. This counts requested piece lengths
at storage entry, not device reads or network bytes. All tested
one-worker, tighter 256 KiB and disjoint controls had equal storage
call counts. Race scheduling changes overlap; its delta result
does not establish an ordinary delta gain. Elapsed observations
are illustrative only (one receipt per arm).

Keep the proven successful-only trial available but do not default
it. Unique misses would still take a per-flight allocation and the
ordinary migrated holdout did not benefit. Any clean version needs
a paying mixed-scope holdout and absence of disjoint allocation
or throughput regression.
