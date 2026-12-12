# MA2243: Borrow, rather than copy, raw bytes of already buffered packs
DF81 prototype atop the MA2241 4 MiB threshold experiment. Keep the exact
whole-record and authenticated sub-block digest operations, but consume a view
of the stable pack bytes instead of copying each large raw record into scratch.
All 26 actual applies had identical publication artifacts, origin traffic,
logical local file reads and restored current/archived bytes.

| Authentic lane | Raw copies avoided per apply | Median paired total-allocation ratio | Median paired wall ratio |
|--|--:|--:|--:|
| nginx | 4,919,060 bytes | 0.964 | 0.987 |
| zstd | 9,442,628 bytes | 0.975 | 0.998 |
| curl | 12,523,283 bytes | 1.062 | 0.982 |

The avoided copy volume is not the amount of allocated memory saved: the baseline
reuses one scratch buffer per pack. Heap history was noisy within the in-process
origin, and the end-to-end timing did not establish a win. No production patch
selected on this evidence. An isolated builder check can measure reusable scratch
without endpoint allocation noise; the separate MA2244 study addresses lifetime.
