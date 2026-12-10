# MA908: remove temporary CAR varints before adding parsed-size state
Native pristine DF64, 4,160 measured exact signed ranges across 26 cells; edge widths and 4,096 deterministic uint64 values matched the real varint encoder. Compare arithmetic width alone, parse-time exact payload size alone, both, and original. CAR recipe-cache bypass is not disk-cold.

| Warm 16,384-section fixture | Width only CPU | Parsed size only CPU | Both CPU | Width only allocated bytes |
|----|----:|----:|----:|----:|
| Header | .514 | .349 | .242 | .734 |
| Early 4 KiB | .547 | .421 | .424 | .749 |
| Late 4 KiB | .463 | .718 | .460 | .600 |
| Post-body padding | .431 | .717 | .489 | .580 |
| Crossing | .476 | .588 | .443 | .582 |
| Index-only | .498 | .776 | .401 | .581 |

Width-only eliminated 95.6–99.1% of measured allocation calls on those warm wide lanes. Cold wide CPU was generally similar since derived index/reparse still dominated. Narrow and unindexed loops are more timing-sensitive. Choose stateless width arithmetic first in MA911; don't claim uniform gains or ship the parsed scalar by default. MA910 isolates a sparse directory on the same optimized section-width and parsed-size basis in all arms. Results saved in compact per-fixture tables.
