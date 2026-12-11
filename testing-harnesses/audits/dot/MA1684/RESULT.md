# MA1684 | Remove unused leaf path construction from dry GC

Both arms include MA1683's no-path-retention dry experiment on DF77/78. Compare the standard sorted walk against a dry-only metadata walk that keeps directory paths for traversal and error reporting but does not construct full paths for leaves. It still calls each leaf's directory-entry metadata lookup, recognizes symlinks without following them, and does not touch the apply walker.

| Owned scratch input | Allocated B, original walk → dry metadata walk | Allocations | CPU median |
|---|---:|---:|---:|
| 2,048 chunks + 512 manifests | 2,951,560 → 2,591,000 | 34,492 → 31,931 | 10.66 → 9.37 ms |
| 10,240 chunks + 2,560 manifests | 14,651,104 → 12,684,840 | 157,188 → 144,387 | 59.58 → 54.24 ms |

All 28 dry reports and 30 signed survivor receipts matched, with exact apply counts on owned scratch. Removing those path strings cut another 12–13% cumulative allocation. This test doesn't claim physical storage or a whole-workload improvement. MA1688 separately tests sorted directory order, unusual roots and symlink behavior before qualification.
