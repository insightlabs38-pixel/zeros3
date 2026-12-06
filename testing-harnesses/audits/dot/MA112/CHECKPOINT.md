# MA112 working checkpoint

- Eighteen native CLR inputs, including the six new LR64 official holdouts: 236,344 identity rows, 42,263 Blob entries and 5,361 user-string entries. Their heaps total 960,456 bytes. Every possible nominated offset, including interior/non-entry bytes and the end, contributed to 960,492 exact ordinal/miss probes.
- Separate two-pass heap allocation, capped row slabs, paged lookup and bit-rank lookup plus combined variant matched exact physical reads/injected errors, heap entries, row lengths/capacity and all 45,700 generated heap parser controls. Page/rank/combined matched 795,672 map-oracle comparisons each (dense, sparse, out-of-order duplicates, and large unsigned offsets).
- Next: benchmark under pinned CPU and independently compare the complete native wire. No preference selected yet.
- First scoped price: combined Newtonsoft decode-context allocation 1,364,724→1,079,600 B and 105→17 allocations. The exact rank index halves lookup time in that fixture (142.0→62.3 µs per 16,000 probes); page lookup alone is much slower (635 µs), despite lower index storage. Do not prefer page before whole native comparison.
