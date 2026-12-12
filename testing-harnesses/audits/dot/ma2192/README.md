# MA2192: Actual stub-index backing under a shared cache budget

Alternate two real offloaded pack indexes for 20 loads; hold the test cap at 4,224 bytes. Both have total serialized size 4,032 bytes. Backing includes the wire buffer and the retained entry/offset backing arrays, not map/order/key overhead, allocator rounding or whole-process RSS. The eviction benchmark preserves the existing soft exception for one oversized resident index.

| Layout/charge | Resident | Reported | Actual backing | Parses |
|---|---:|---:|---:|---:|
| Stock/wire | 2 | 4,032 | 4,992 | 2 |
| Compact/wire | 2 | 4,032 | 4,128 | 2 |
| Stock/backing | 1 | 2,544 | 2,544 | 20 |
| Compact/backing | 2 | 4,128 | 4,128 | 2 |

Compact layout removes 864 bytes of backing in this fixture while preserving all decoded entries. Charging the old backing alone may induce churn. Keep accounting independent of layout qualification; this targeted cap is not representative of steady state by itself.
