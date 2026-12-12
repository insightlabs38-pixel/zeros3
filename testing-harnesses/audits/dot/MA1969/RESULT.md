# MA1969: Preserve both ordered fast paths before partitioning

Thirty-two evenly spaced probes choose the sorter only. If
the samples are almost monotone in either direction, use the
stock sort. Otherwise use the exact in-place prefix partition.
Every digest and length still matches the full reference order.

| 1,048,576-row native digest trace | Stock CPU ms | Guarded CPU ms |
|---|---:|---:|
| Spread | 387.23 | 272.15 |
| Repeated | 456.07 | 204.69 |
| Ascending | 20.40 | 20.29 |
| Descending | 23.76 | 23.92 |
| Nearly ascending | 219.07 | 208.96 |
| Nearly descending | 229.89 | 232.80 |

Four rotated pairs per geometry, also measuring 16K, 64K and
256K rows. Ordered and nearly ordered controls no longer hit
the expensive reverse partition. No extra measured heap in
the candidate. The exact comparator and order are unchanged;
the sample cannot exclude, modify or truncate a digest.
