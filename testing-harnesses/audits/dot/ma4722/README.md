# MA4722 complete: isolate file handles from read-scratch reuse

Eight balanced rounds, four arms, exact signed fresh and rerun
phases under DF121/122. All 64 measured phases per lane used one
signed batch and no fallback. The 192 signed body checks per lane
matched. Ordinary and race passed.

| Fresh median | Stock A | Handles only | Handles + scratch | Stock A2 |
| --- | ---: | ---: | ---: | ---: |
| Normal allocated MB | 28.67 | 28.30 | 3.23 | 28.49 |
| Normal wall ms | 41.21 | 41.09 | 39.12 | 42.04 |
| Normal process CPU ms | 78.96 | 77.14 | 74.56 | 80.85 |
| Pack opens | 503 | 0 | 0 | 503 |
| Race allocated MB | 28.81 | 28.45 | 3.67 | 28.63 |
| Race wall ms | 164.43 | 155.36 | 74.64 | 164.25 |

Handles remove repeated physical opens in this warmed FD fixture;
worker scratch accounts for nearly all the allocation reduction.
Reruns do not consistently benefit. Race timing is not general
production timing. [MA4724](../ma4724/PLAN.md) qualifies the clean
implementation with mixed-codec, authority and recovery controls.
