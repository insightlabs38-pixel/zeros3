# MA2125: test size scheduling instead of repeated scratch growth

Alternate native verification of rising, falling and alternating
compressed segment sizes. Compare stock, chronological per-worker
growth, and descending scratch-size classes with stable ties.
Only independent verification tasks reorder: the logical segment
chain, SHA and index checks still match exactly, including native
deep verify and reopened survivors.

| Physical segment order | Stock / check | Chronological growth | Size classes |
|---|---:|---:|---:|
| Rising | 2,112,146 B | 3,128,012 B | 2,112,202 B |
| Alternating | 2,112,179 B | 2,210,491 B | 2,112,242 B |
| Falling | 2,112,146 B | 2,112,147 B | 2,112,211 B |

Seven rotated direct-verifier trials, 32 verifier calls per arm.
Ordering removed the 48% rising allocation penalty. CPU remains
mixed; rising paired CPU was 1.066× stock after ordering, while
wall was .962×. Do not claim a general verification speedup.
MA2126 checks actual shared opens and records I/O advice limits.
