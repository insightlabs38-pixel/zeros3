# MA1311: one live encoded prune frame instead of the entire staged plan

On the exact MA1308 engine, compare complete encoding with a
test-only visitor that hands identical frames to its consumer one
at a time. Two GCs before baseline and two at the first-frame
boundary. The input version plan stays live in both arms. All 40
cells matched frame count and one SHA over length-prefixed frames.

| IDs / target | Frames | Total encoded bytes | Median additional Go heap at first frame |
|---|---:|---:|---:|
| 1,024 / 48 KiB | 2 | 47,930 | 50,992 → 49,152 B |
| 8,192 / 48 KiB | 9 | 383,637 | 407,936 → 49,152 B |
| 65,536 / 48 KiB | 67 | 3,068,647 | 3,266,304 → 49,152 B |
| 1,024 / narrow 120 B | 1,024 | 151,552 | 191,104 → 160 B |

For the widest plan, absolute live heap at the boundary moved
18,941,760 → 15,724,608 B: the input plan still dominates.
Savings concern serialized staging, not maximum process RSS,
complete apply memory or disk allocation. No timing claim
with forced GCs. Preserve exact frame order and existing commit/
format transitions in any clean visitor port.
