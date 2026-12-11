# MA1157: legacy JSON projection helps long-key reopen memory, not the short-key control

Actual persisted JSON journals written with compact PUTs off on closed DF69/70. Two real native fixtures generated with 600 and 1,800 mixed overwrite/delete operations; latter uses long keys. Six counterbalanced pairs per fixture, checkpoint loading disabled. All reopens reproduced the exact live object and retained-history dumps; DF69's existing JSON equivalence check passed. This is an ordinary instrumented comparison, not a clean patch.

| Journal fixture | Reopen time, median paired | Allocated bytes, paired range | Allocation count, paired range |
|---|---:|---:|---:|
| 600 operations, short keys | 1.016× (0.879–1.499×) | 1.006–1.007× | 0.947–0.948× |
| 1,800 operations, long keys | 0.834× (0.458–1.184×) | **0.942× across all six** | 0.942× across all six |

Hold the blanket projection. The 20% parser-only gain becomes 5.8% fewer allocations by bytes on the long-key native reopen, not an end-to-end time claim. The short-key sample does not benefit by bytes. A length-guarded path is a separate candidate; keep the binary codec and existing fallback unchanged.
