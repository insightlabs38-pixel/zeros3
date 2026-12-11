# MA1423: exact membership avoids stale sampling, but index revalidation is not free

Three real raw-pack shapes. On changed live membership the prototype re-sampled, matching the stock estimator's fresh decision and exact float bits. On unchanged partial, the validated physical index's membership bitmap reused the estimate and read zero sample payload bytes. No primary-only count or hash collision assumption was used.

| Records | Existing memo hit | Exact bitmap hit | Stock cold sample |
|---|---:|---:|---:|
| 256 | 294 µs / 749 KB | 30 µs / 32 KB | 457 µs / 855 KB |
| 4,096 | 51 µs / 749 KB | 492 µs / 479 KB | 1,191 µs / 1,345 KB |
| 16,384 | 72 µs / 749 KB | 1,691 µs / 1,330 KB | 2,650 µs / 2,264 KB |

Medians of seven rotated one-pack trials including TotalAlloc deltas. The exact check touched 13 KB, 213 KB, or 852 KB of index rows per unchanged pass, and still paid for index validation. The old hit performs no index/sample reads, but constructs a compression context eagerly anyway: the same ~749 KB in every shape. Production pays that context once per screen, not once per memoized pack. Isolate that avoidable allocation first; do not put whole-index bitmap validation on the default hit path without a cheap exact unchanged guard. This experiment does not resolve stale memoization by itself in production.
