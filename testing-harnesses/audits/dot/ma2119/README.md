# MA2119: scratch and duplicate opens in sealed history verification

Compare stock, a right-sized worker buffer bounded by the largest
segment, reusing the verified file descriptor to parse its index,
and both changes. Two real journal panels: eight small segments
(largest 2,068 stored B); three mixed segments (largest 1,473,514 B).
Seven rotated pairs, 32 native verifier calls per arm. Every
descriptor byte and authenticated index entry matched; deep
verification and sampled surviving object bytes also matched.

| Panel | Stock allocated per verify | Size scratch | Reuse file | Both |
|---|---:|---:|---:|---:|
| Short | 2,112,891 B | 19,489 B | 2,110,907 B | 17,505 B |
| Mixed | 2,105,038 B | 2,105,038 B | 2,104,302 B | 2,104,278 B |

Short-panel scratch sizing improved both CPU and wall time in all
seven pairs. This is direct verifier work, not complete startup.
Mixed-panel file reuse alone had 1.111× median paired CPU and only
one win, so do not include it on these results. Global buffer sizing
cannot help when only one segment is wide. MA2121 tests allocating
scratch incrementally per worker instead.
