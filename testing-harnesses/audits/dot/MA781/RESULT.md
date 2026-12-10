# MA781: Physical archive order admits an exact linear trial

Closed DF63, five real native checkpoint archives. Checked physical frame geometry, page SHA, exact parent-child checks, contiguous leaf ranges and agreement with incumbent metadata archive verification. Every producer archive placed ordered leaves first, then parents after their children. This describes current writer output, not a new condition on valid input.

| Rows | Buckets | Pages | Leaves / max pending references | File bytes |
|---:|---:|---:|---:|---:|
| 0 | 1 | 1 | 1 / 1 | 94 |
| 96 | 1 | 3 | 2 / 2 | 8,811 |
| 960 | 1 | 18 | 17 / 17 | 86,201 |
| 2,880 | 32 | 52 | 49 / 49 | 298,788 |
| 6,144 | 5 | 107 | 104 / 104 | 596,568 |

Peak pending state is essentially leaf count here, not tree depth. Before accepting any read-path patch, cap frontier memory, verify every exact row, and retain the current verifier for valid reordered frames. This probe changed no source or files read by production.
