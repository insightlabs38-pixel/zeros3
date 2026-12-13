# LR793: align shared verification runs before pricing cache eviction

[Bringmann and Chaudhury](https://drops.dagstuhl.de/storage/00lipics/lipics-vol122-fsttcs2018/LIPIcs.FSTTCS.2018.40/LIPIcs.FSTTCS.2018.40.pdf)
describe weighted common subsequences. [Cross-Backup First, 2026](https://www.mdpi.com/2079-9292/15/20/4712) exploits alignment
when choosing delta bases, and [Residency-Aware Rewriting](https://doi.org/10.1016/j.future.2026.108788)
studies fragmentation and reuse across restore cache residencies. Their
storage/layout choices are different. Here no object or stored bytes
change; only the order of reading across two verification streams does.

The model finds an exact maximum-weight matching subsequence of the
two streams, then verifies that each stream's original order survives.
It uses the same byte-budget farthest-next-use policy in both arms.
Maximum-weight alignment is not global optimality after caching.

At the engine's normal 64 MiB budget, model output:

| Synthetic shape | Reads before → after | Stored-byte proxy before → after |
|---|---:|---:|
| Two rotated blocks | 780 → 640 | 83.9 → 67.7 MB |
| Three rotated blocks across two streams | 1,132 → 960 | 121.0 → 102.4 MB |
| Repeated blocks | 926 → 789 | 100.8 → 84.6 MB |
| Identical, disjoint, sparse edits, displaced | Tie | Tie |

Also run 1, 8, and 32 MiB budgets; all per-member sequences match.
No measured speedup or default policy. Use actual reassembled release
archive bodies next; charge the DP's work and memory, compare physical
pack record bytes, and recompute both object digests.

