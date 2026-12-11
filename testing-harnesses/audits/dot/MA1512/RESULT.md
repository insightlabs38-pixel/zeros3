# MA1512: resolve the same raw-sampler positions without a dense prefix table

DF72 generates at most 16 byte positions, then uses a prefix-end slice sized to every live record for binary search. Keep exactly the same PCG seed, strata, ordinal order and lower-bound behavior. Sort only the 16 positions, sweep the records once and scatter results back to the original stratum order. No policy, sampled payload, cap, or compression behavior changes in this prototype. All 15,360 ordinal choices matched across 15 count/shape fixtures and 64 seeds.

| Live records | Stock projection | Sweep projection | Allocation |
|---:|---:|---:|---:|
| 32 | 337 ns | 399 ns | 272→16 B |
| 512 | 1.98 µs | 1.24 µs | 4,112→16 B |
| 8,192 | 24.08 µs | 14.87 µs | 65,552→16 B |
| 131,072 | 268.27 µs | 174.21 µs | 1,048,592→16 B |

This isolates projection; actual index loads and compression still occur. Keep binary search for small tables rather than assuming the large case applies. Try a width-gated exact production port against real native estimates with partial read budgets and wrapped errors unchanged. Verify the physical lifecycle before recommending an optimization.

Reproduce with the supplied native test at the pinned DF71/72 baseline.
