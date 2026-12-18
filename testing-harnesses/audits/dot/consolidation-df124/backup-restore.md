# Resume existing backup files with a reusable SHA-256 state

**Selected: resumed verification only.** When a checkpoint says a file may be reused, the restore operation resets one hash and reuses one fixed digest buffer instead of allocating both per file. Every existing size/digest check, sparse read, recopy, directory cleanup, durable batch, and inventory format stays unchanged. Fresh writes keep their old hash path.

| Controlled stage | Stock → selected | Outcome |
| --- | --- | --- |
| Actual ext4 staging: 2,048 already-present files, six brackets | 2.63 → 2.30 MB, 22,657 → 18,564 allocations | 18.67 → 17.26 ms raw median; 3/6 strict flank wins |
| Independent mixed/sparse holdout: 512 already-present files | 0.867 → 0.787 MB, 5,827 → 4,804 allocations | CPU 13.56 → 13.21 ms; CPU and wall each 4/6 flank wins |
| Fresh copy hash reuse, same mixed holdout | 1.089 → 1.007 MB | CPU 70.31 → 79.45 ms, no strict CPU wins; held |
| Resume-only contiguous reads up to 4 KiB, on top of hash reuse | 17.30 → 27.52 ms in the small-file panel | 1/6 flank wins; mixed holdout also slower, held |

The mixed resume holdout used the combined candidate, but all 512 files were confirmed reused, so its fresh-copy change did not execute. This is an allocator improvement on resume, not an overall restore speedup. The synthetic filesystem panels cover empty files and true sparse holes around the 4 KiB threshold as well as a 2 MiB hole; missing and same-size wrong-digest staging files are re-copied, and exact data and cleanup match stock.

[Reproduction and measured controls](backup-restore-reproduction/README.md) · [Replay receipt](replay.log).
