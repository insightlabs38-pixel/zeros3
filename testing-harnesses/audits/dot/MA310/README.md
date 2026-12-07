# MA310: Neighboring requests disambiguate restart churn, but weakly

**Promising, not selected.** Condition inherited-first eviction on a second
miss for the same object in a 33 KiB bounded four-way evidence table. Compare
the normal burst on evidence with a cap of eight inherited removals per
eligible fill. This is a harness-controlled trigger of the native cache
policy, not a production data-plane integration.

| Case | Stock misses | Second miss, burst | Second miss, cap eight |
|---|---:|---:|---:|
| 8 MiB disjoint recurring | 1,520 | 738 | 1,520 |
| 8 MiB half-overlap recurring | 1,330 | 477 | 1,252 |
| 8 MiB returning skew | 212 | 227 | 217 |
| 32 MiB disjoint recurring | 5,720 | 2,906 | 5,720 |
| 32 MiB half-overlap recurring | 5,005 | 1,535 | 5,005 |
| 32 MiB new scan, then old returns | 1,430 | 1,430 | 1,430 |
| 32 MiB scan with intermittent duplicates, then old | 1,251 | 1,251 | 1,251 |

16 workload/budget pairs × three arms, all returned hits exact. For 32 MiB
disjoint the second phase still misses on every object, but phase three
has 46 misses and phase four zero. The scan cases no longer have MA309's
reheat penalty. The 8 MiB returning skew case regresses about 7%; the fixed
cap blunts much of the positive case and does not fully remove regressions.

Retain this as an evidence trigger, not a new default. Next try a recent
burst of repeated misses and weak current hits, with thresholds frozen
before testing thin overlap and bursty skew. Check memory/lock cost and
real reader integration only if wider holdouts pass.
