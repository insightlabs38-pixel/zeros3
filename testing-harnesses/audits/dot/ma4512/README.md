# MA4512: real 617-field holdout confirms append churn and changes reclaim
The [UCI ISOLET](https://doi.org/10.24432/C51G69) holdout (see LR1102) supplies actual native Vortex/Parquet writer inputs. Pristine ordinary CDC, independent ext4 stores, exact signed reopened reads and deep verification both ordinary/race. Across race the Parquet append cohort's absolute allocation is one extra 4 KiB block throughout; incremental allocation is identical.

| Change | Parquet extra retained bytes | Vortex extra retained bytes | Parquet total after prune/GC | Vortex total after prune/GC |
|---|---:|---:|---:|---:|
| One revised field | 434,176 | 233,472 | 9,736,192 | 5,824,512 |
| Scattered updates | 4,845,568 | 5,582,848 | 14,147,584 | 5,611,520 |
| 256-row append | 983,040 | 6,762,496 | 10,285,056 | 6,791,168 |

Vortex again retains less in absolute terms on this table while the append costs 6.88× more additional space. Scattered Vortex updates now free 5,566,464 allocated bytes on expiry and ordinary GC, unlike the small synthetic table's one-block reclaim. Source byte churn and pack liveness cannot be conflated. Fixture scripts parse ordinary public features, control actual deltas and exclude the label. No broad format, deployment or default claim.
