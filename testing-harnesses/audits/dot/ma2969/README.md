# MA2969 · Single index lookup is exact, not a dependable stats speedup

On integrated DF92/93, use the first deciding grouped location
for record-byte accounting rather than re-querying the map.
Unknown records still use the legacy Stat; deciding tombs still
count zero. Five interleaved paired global stats calls, separate
prefix controls, and 144 signed comparisons all matched. Final
group files were unchanged.

| Native inventory | Paired CPU | Paired wall |
|---|---:|---:|
| Grouped dense | 0.936× (4/5) | 0.910× (3/5) |
| Grouped live/orphan | 0.996× (3/5) | 0.993× (3/5) |
| Converted legacy control | 0.956× (4/5) | 0.950× (4/5) |

Allocation was essentially unchanged. The legacy path should
not benefit from this grouped lookup change; its comparable
movement puts the apparent dense win in perspective. Hold the
optimization alone. MA2972 checks whether reusing a measured
record size across subtotal loops beats the same-call A/A arm.
