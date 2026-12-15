# MA4054 results

Pristine DF110/111; one ordinary run with four order-rotated rounds,
one race run of all arms. The exact structured dry-run plans, journal
non-mutation, two frame widths, relocation, non-relocation, residual-on
and residual-off wire bytes, and decoded target bytes all matched.

| Arm | Tensor allocation | Tensor median elapsed (paired wins) | Mixed allocation | Mixed median elapsed (paired wins) |
|---|---:|---:|---:|---:|
| Stock | 1,010,073,904 B | 1.462 s | 142,432,648 B | 0.365 s |
| Reserve envelope + lanes | 904,142,532 B | 1.401 s (3/4) | 142,967,096 B | 0.342 s (2/4) |
| Lazy residual ops | 1,018,000,820 B | 1.586 s (2/4) | 145,876,120 B | 0.325 s (3/4) |
| Both | 904,713,232 B | 1.559 s (2/4) | 142,162,728 B | 0.496 s (1/4) |

About 106 MB less allocated per tensor dry run is reproducible with sizing;
no broad timing claim and no stable mixed holdout reduction. Drop the lazy
operation experiment. Attribute final envelope vs residual lane sizing in
MA4068 before choosing a clean patch; test split recoding independently.
