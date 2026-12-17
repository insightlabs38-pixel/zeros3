# MA4838: bounded row reservation pays on the signed paged path

Reserve one typed slice only once 1,024 ordered rows have passed existing
page checks, when the declared size is 4,096–32,768. Keep all end counts,
portable SHA, and routed calls as stock. Narrow ceiling prevents a very
large reservation based on an index claim. Baseline and candidate exact
signed views and exact portable bytes, same-/cross-store differential and
snapshot witness all passed ordinary and race. Two locally constructed
count inconsistencies (1,024 and 24,001 versus 24,000 actual) refused with
the same store error and non-success signed result in both arms.

| 24k rows | Median allocation MB A / reserve / B | Median elapsed ms A / reserve / B | Reserve beats both timings |
|---|---:|---:|---:|
| Ordinary paged | 82.682 / 74.809 / 82.681 | 71.70 / 64.48 / 77.66 | 2/3 |
| Race paged | 82.741 / 74.876 / 82.743 | 485.61 / 453.09 / 471.92 | 2/3 |
| Ordinary legacy (unchanged) | 73.863 / 73.864 / 73.863 | 88.57 / 80.70 / 76.96 | 2/3 |
| Race legacy (unchanged) | 73.868 / 73.868 / 73.868 | 910.49 / 894.19 / 1265.06 | 2/3 |

About 7.87 MB less combined allocation on this paged fixture, not a
confirmed latency gain (even unchanged legacy won 2/3). The model's
theoretical transient bytes are not runtime bytes or retained memory.
Progressively increasing capacity using verified progress is a possible
follow-up to cap allocation on incomplete trees more tightly. No default
or cross-build claim yet; exact producer-ready qualification is separate.
