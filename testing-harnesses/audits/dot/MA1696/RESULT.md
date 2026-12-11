# MA1696 | Sparse rank scratch saves too little on rotated memo marks

Real pinned current DF77/78 online-mark captures with 8,192 live roles; every sample gets a fresh native pinned view. Reuse cases have a real verified memo, with 7,156 reused manifests and exact rotated reads. Compare stock rank storage to ranking only the actual sparse read set; full-read shape keeps the incumbent. All 28 exact live sets and signed survivor responses match.

On reused marks, cumulative allocation changes from 9,514,200 to 9,401,560 B (1.2%) and allocation count is unchanged. Warm median wall changes 12.09 → 13.24 ms. The full-read control is effectively flat in bytes. No production change; the extra rank copy isn't justified.
