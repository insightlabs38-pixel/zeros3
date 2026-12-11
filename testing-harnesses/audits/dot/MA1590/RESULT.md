# MA1590: fixed inflater scratch split under signed concurrent reads

DF73/74, holdout curl and nginx release contents in actual warm
packs, four clients and five paired rounds. Reopen the store on
every arm: with a reused store, cached small reads can bypass
the decoder, invalidating the comparison. Report first-use pool
allocations separately; repeated keys within each arm intentionally
include ordinary cache reuse. All 9,600 signed responses exact.

| Fixture | Lane | Median CPU ratio | Median p95 ratio | Median request allocation ratio |
|---|---|---:|---:|---:|
| curl | small | .94 | 1.05 | 1.000 |
| curl | large | 1.00 | .98 | .999 |
| curl | mixed | 1.03 | 1.13 | 1.000 |
| nginx | small | 1.05 | .98 | 1.000 |
| nginx | large | .83 | 1.15 | 1.013 |
| nginx | mixed | 1.06 | 1.04 | 1.004 |

The same decoder path count was reached in every matched lane.
The large lane built table state and zero optional pads in both
holdouts; the mixed lane built both. The isolated pool allocation
saving did not improve whole-request allocation materially,
and mixed median CPU rose on both corpora. No production change.
