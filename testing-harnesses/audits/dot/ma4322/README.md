# MA4322: URL sizing sample is not a reliable estimate

Exact signed first/continuation pages under stock, sampled size,
and sample-gated exact count. Six rotated native ordinary rounds
plus race, 72/12 cells. Existing signed URL and XML checks passed.

| Escaping placement | Stock alloc | Estimated reserve | Gate then count |
|---|---:|---:|---:|
| Dense | 6.994 MB | 3.455 | 3.454 |
| Sampled keys only | 2.085 MB | 2.905 | 2.085 |
| All except sampled keys | 7.100 MB | 7.100 | 7.100 |
| Long plain ASCII keys | 1.948 MB | 1.948 | 1.948 |

Sample-only reserve overallocates 39%. Exact removes that penalty
but adds a second pass (sample-only median CPU 2.68 → 3.02 ms);
both variants miss the reversed placement. Dense CPU was 5.48
stock, 5.17 estimated, 3.82 exact ms; each beat stock in 5/6
pairs and allocations in 6/6. The claim is this local signed
benchmark, not typical production key distribution.
Hold the estimator as a default. MA4336 tests a deferred,
one-time exact reserve rather than guessing from key positions.
