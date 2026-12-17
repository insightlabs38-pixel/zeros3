# MA4706 complete: binary source refs do not accelerate fresh signed forks

Stock/binary/stock on intact DF121/122, five rotated rounds, 128 mixed
objects per signed batch. Candidate carried the authenticated binary
source refs into the same full commit verifier. Both lanes passed with
identical signed outcomes, a single batch and no fallback each time,
and all 90 signed readback bodies per lane exact.

| Median ordinary phase | Stock A | Binary | Stock A2 |
| --- | ---: | ---: | ---: |
| Fresh wall | 42.48 ms | 41.86 ms | 38.89 ms |
| Fresh process CPU | 82.66 ms | 78.23 ms | 75.51 ms |
| Fresh allocation | 28.460 MB | 28.502 MB | 28.534 MB |
| Rerun allocation | 0.989 MB | 0.941 MB | 1.042 MB |

Fresh stayed between the two stock medians, as it did under race
except negligible fresh allocation differences. Rerun allocation
beat both controls in all five rounds in each lane, but the fresh
target did not improve; this is not a default candidate.
[MA4714](../ma4714/PLAN.md) profiles stock signed fresh forks to
choose the next frontier instead of repeating reference variants.
