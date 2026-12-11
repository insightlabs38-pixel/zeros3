# MA1495: constant-time exact remote-index recency

The parsed remote read-index cache currently searches the resident key slice under one mutex, then moves the suffix. Neither the tail shortcut nor reverse scanning dominates across localities. An intrusive two-way queue holds neighboring entries in the map value, preserving current LRU semantics. All 131,072 hits/inserts across four capacities and four tapes matched exact resident order and evictions; every evicted test node had both links cleared before release.

Measured map hit and recency movement together, without lock scheduling, file IO, or parsing. At 4,096 residents:

| Workload | Stock slice | Tail guard | Intrusive LRU |
|---|---:|---:|---:|
| Repeat | 11,911 ns | 958 ns | 24 ns |
| Mixed | 14,041 ns | 13,750 ns | 28 ns |
| Oldest-first rotation | 1,335 ns | 1,412 ns | 90 ns |
| Uniform | 8,456 ns | 8,472 ns | 38 ns |

Also won every median at 32 and 256 entries. The modeled extra bytes are two pointers per cached index after replacing the order-slice keys (48-byte link/key structure vs 32-byte existing key), excluding allocator rounding and map. These local-maintenance ratios are not whole-request speedups. Port only with valid real-sidecar controls and race checks; hold cache charge rules fixed during comparison.

Copy the test into DF71/72 with the MA1492 helper. Run the test and benchmark named in the receipts.
