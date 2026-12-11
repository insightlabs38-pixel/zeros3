# MA1310: one-byte varint fast path does not win every real row mix

Clone the exact shared wire cursor with a portable one-byte unsigned
fast check and unchanged standard fallback. Eight paired repetitions
per cohort, full typed decoder on actual checkpoint-backed rows,
rather than a synthetic integer loop. All 48 cells used the same
records; full decoded values, scalar boundary probes and allocation
counts matched (within ordinary measurement noise).

| Per repeated batch | Stock → fast median process CPU | Wins out of 8 |
|---|---:|---:|
| Wide, 13,824 versions | 6.95 → 6.45 ms | 6 |
| Deep, 80,640 versions | 39.94 → 37.63 ms | 5, one tie |
| Curl-name holdout, 23,040 versions | 10.91 → 10.94 ms | 5 |

Wide/deep give suggestive 6–7% median gains; the holdout is flat
and paired variation is material. This does not demonstrate a portable
default win or justify new encoding or assembly. [LR462](../LR462/RESULT.md)
distinguishes the primary integer microbenchmarks from the complete
record pipeline. Keep the prototype, not a default production change.
