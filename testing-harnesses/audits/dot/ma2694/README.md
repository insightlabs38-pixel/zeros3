# MA2694: guarded digest sorting on independent release holdouts

Four repetitions per arm, identical cloned inputs. The in-place MSD
partition is independent of the output identity and uses the old checked
deduplication rule. The reverse and forward guards first check if sorted;
the sample guard selects a sort using only 33 regularly spaced points.

| Input | Stock | MSD | Reverse | Forward | Sample |
|---|---:|---:|---:|---:|---:|
| Original CMake | 1.95 ms | 0.83 | 1.04 | 0.87 | 0.83 |
| Curl release holdout | 0.88 | 0.36 | 0.33 | 0.34 | 0.83 |
| CMake release holdout | 0.86 | 0.35 | 0.34 | 0.35 | 0.34 |
| Already sorted | 2.82 | 2.71 | 2.47 | 2.54 | 2.32 |
| One digest | 3.11 | 3.88 | 3.04 | 3.21 | 2.62 |
| Same first eight bytes | 30.23 | 50.38 | 68.95 | 50.59 | 56.15 |

Every guard produced identical sorted rows at all sizes and under the
race detector. The late single inversion and shared-prefix controls
showed enough losses to keep these out of the engine unchanged. The
sample arm also had a noisy curl holdout. Follow with a prefix-skew
guard and alternating measurements before qualifying a production variant.
