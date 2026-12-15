# MA3349: real small-file pack holdout rejects fixed-table changes

The real independent pack encoder read complete 32–4,096 B
files from two SHA-pinned releases. Record payload/codec
hashes and output sizes matched in all arms. Ordinary and race matched. Independent
inflate and planner prices matched sampled records.

| Input | Files | Fixed blocks | Stock first / last | Copy | Borrow |
|---|---:|---:|---:|---:|---:|
| curl 8.24.0 | 3,742 | 3 | 83.59 / 82.85 ms | 82.86 ms | 91.78 ms |
| CMake 4.3.6 | 21,980 | 4,642 | 244.34 / 246.25 ms | 271.42 ms | 237.68 ms |

Medians of four paired rounds with stock before and after.
Borrowing beat both controls in two of four CMake rounds
and one of four curl rounds; copies won one of four in each.
Median allocations and exact stored bytes were unchanged. This does
not support transferring the MA3340 synthetic speedup to a
default. Keep both prototypes for later reuse.

The MA3353 sufficient Huffman-cost certificate identified
zero early fixed decisions and zero early rejections in all
25,722 natural files. Its arithmetic holds; its usefulness
did not transfer. No writer early-out was implemented.
