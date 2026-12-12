# MA2124: native seal worker scratch under rising segment sizes

Held-out real journals with the same size ladder in opposite orders.
Compare stock, global maximum sizing and per-worker geometric
scratch. All descriptors, verified indexes and sampled survivor
bytes stay exact. Seven pairs per order, 32 direct verifier calls
per mode; warm files and fresh verifier state.

| Segment order | Stock allocation per verify | Per-worker growth |
|---|---:|---:|
| Falling sizes | 2,112,138 B | 2,112,139 B |
| Rising sizes | 2,112,162 B | 3,128,029 B |

The rising panel allocates 48.1% more and has 1.118× paired CPU
and 1.131× paired wall ratio. Falling sizes stay near parity.
This invalidates choosing chronological per-worker growth from
just the short/mixed/balanced panels. Global maximum is the simple
fallback; MA2125 tests whether scheduling independent file
verification by scratch size can keep the mixed benefit without
the growth tax. The persisted journal chain stays in original order.
