# MA1321: flattening retirement scratch is not a safe default win

The experiment shared one growable frame-owned digest array with
per-key offsets instead of allocating one removal slice per changed
key. Removal totals, full survivor rows, retired ring order, pending
count, and wholesale flags stayed identical, including repeated
ordinary frame entries. The four resident-checkpoint controls used
seven alternating measured rounds.

| History setup | Allocated bytes, old → flat | Allocations, old → flat |
|---|---:|---:|
| 1,024 keys, narrow | 2,024,168 → 2,126,440 | 20,512 → 17,455 |
| Deep, retain one | 2,142,904 → 2,129,976 | 14,481 → 13,985 |
| Deep, retain majority | 2,067,640 → 2,103,864 | 14,865 → 14,557 |
| Repeated frame entries | 171,832 → 180,280 | 1,558 → 1,448 |

Control versus candidate is plan preparation, not synchronized
store apply. Fewer allocations did not reliably reduce bytes or
wall time. The wide fixture allocated 5.1% more; the retained-majority
fixture was slower at the median. No engine change selected.
