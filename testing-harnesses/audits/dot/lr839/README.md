# LR839 · Does head compression transfer to snapshot-session keys?

The [2026 VLDB Journal comparison of B-tree compression](https://cs.purdue.edu/homes/csjgwang/pubs/VLDBJ26_BtreeCompression.pdf), Sections 2.2 and 4.2, distinguishes head compression, including suffix-only comparisons, from separator truncation. ZeroS3 has no mutable B-tree in this path: we tested head compression alone, with full exact keys and no decompression in lookups. The [2025 two-level string dictionary study](https://doi.org/10.1016/j.is.2024.102490) motivates a block directory but its external-memory results do not transfer directly to these in-RAM sessions.

252,552 exact ranks across CMake, curl, nginx and zstd release names plus two controls. Global prefixing saves 9–11% over the flat model when a checkout shares a first path component; it saves nothing in the split-root holdout. Blocks of 32 save 13–24% on original names and 0–9% on split roots, with 0.2% overhead on incompressible keys. The mixed long-prefix control is a positive control, not an expected workload. Group probes omit the inner binary search; no latency claim. Worth measuring a global prefix only after the simpler native flat arm passes.

Run `python3 lr839/rank.py lr621/corpus/{curl-8.24.0,nginx-1.28.3,zstd-1.5.7}.tar.gz lr735/fixture/cmake-4.3.6.tar.gz`.
