# MA3377: measure general decoder cost before adopting the shared age selector

MA3376 shares the typed field/time decoding code. The focus
gate proves equality, not performance for ordinary archive
lookup. If the candidate seals, compare pristine decoder and
refactored decoder on identical published 32- and 4,096-version
point reads, plus protected, partly expired, and all-expired
age plans. Do not include the prune writer in the timing.

Read from the same warmed persistent table, use balanced
order, and repeat useful work per timing sample. Match plans,
exact known timestamps, ordinary decoded identities and
storage. Report CPU/elapsed and allocations separately.
Require that the normal point decoder does not show a
meaningful regression. Retain a density negative rather
than optimizing a noisy single-run win.

## Result
Ordinary and race comparisons passed on the same verified published rows.
Short ordinary (32 entries) legacy/shared medians were 5.56/5.56 µs
with identical 11,008 B; the median of six within-round ratios was
1.026×, and five rounds favored legacy. Wide (4,096 entries) sample
medians were 926/954 µs with indistinguishable 1.409 MB; four of six
rounds favored legacy, with the paired median 1.019×. The broad
decoder refactor is not needed to get the planner win. Prefer proving
an age-only patch with the incumbent decoder literally unchanged.
No claim of a decisive general slowdown.
