# MA473: guarded word unpack once per Parquet run
**Active.** Apply the wide check at the start of a packed run rather than in the leaf helper. The narrow and truncated-tail path still calls exactly the original helper. Verify bit-identical layouts, explicit run headers, unused tail values and whole native page/range replay. For wide prefixes use one mask and an in-range 64-bit little-endian word. This is a CPU-only optimization, not FastLanes wire adoption.

Base 0d69ece0beb2c0d2e8d69f45fa8becda518a4a2629606f4eb250e052e66840c0. Use MA465's actual fixtures and both test files; run TestMA(465|473) plus BenchmarkMA(465|473) in matched reverse process order. Do not select if the native panel or unchanged narrow paths regress.
