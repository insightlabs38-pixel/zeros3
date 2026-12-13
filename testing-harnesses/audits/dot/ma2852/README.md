# MA2852: do not build the column for an open-segment insertion

Shape each arm with the real descriptor replacement lifetime:
a successor replaces one open segment with a sealed descriptor,
which invalidates the old column. All final duplicate decisions and
retirement semantics matched. This is a shaped native-state sequence,
not physical segment seal latency.

| Workload | Eager builds | Closed-only builds | Closed-only CPU |
|---|---:|---:|---:|
| 4,096 descriptors, stable burst | 1 | 1 | 0.166× |
| 4,096, mixed seals | 25 | 24 | 0.918× |
| 4,096, active-only seals | 192 | 0 | 1.006× |
| 65,536, mixed seals | 7 | 6 | 0.663× |

Eager column construction on the active-only shape used 13.6% more
CPU, so it is excluded. The extra heat counter did not justify its
complexity: it skipped the large mixed burst's useful work.
Select the simpler no-open-build guard **for independent
qualification**, not a general all-workload speed claim.
[Evidence](raw/summary.json) · [MA2853 qualification](../ma2853/PLAN.md).
