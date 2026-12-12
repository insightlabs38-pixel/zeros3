# LR596: ordinary repack percentage versus disk space and writes

Native DF79 on ext4. Six transaction-segment cohorts (16 objects each, 384 KiB) retain 0, 4, 8, 12, 14, and all 16. Compare 50/75/90% live-share thresholds after ordinary offline GC, no recompression. Two rotated repeats each with independent random bytes and slices of the exact Go SSA source tar with 2 KiB deterministic version edits, allowing overlapping content and cross-cohort references. All 648 signed range checks after reopen matched.

| Data | Threshold | Allocated after repack | Pack bytes written |
|---|---:|---:|---:|
| Independent | 50% | 23.78 MB | 4.73 MB |
| Independent | 75% | 22.20 MB | 9.46 MB |
| Independent | 90% | 21.40 MB | 14.97 MB |
| Source-derived | 50% | 20.02 MB | 2.37 MB |
| Source-derived | 75% | 16.58 MB | 7.92 MB |
| Source-derived | 90% | 16.58 MB | 7.92 MB |

50→75% spent 4.73 MB to reclaim another 1.59 MB on independent data; on overlapping source it spent 5.55 MB for another 3.44 MB. Raising to 90% spent another 5.52 MB for only 0.79 MB more independent space and selected exactly the same physical work as 75% on the source holdout. No default change: one live percentage is not a substitute for separate space and rewrite budgets. Wall time from two paired runs is only illustrative.

Recreate the exact 15,257,600-byte corpus with GNU tar and official Go 1.27.0 source/toolchain:
```sh
tar --sort=name --mtime=@18000 --owner=0 --group=0 --numeric-owner -cf ssa.tar \
  -C "$GOROOT/src/cmd/compile/internal" ssa
sha256sum ssa.tar  # 78d996941eadb82d401806c5692cc4849f287c6d7ef2250dca6afd94ed43bef9
LR596_CORPUS="$PWD/ssa.tar" GOTMPDIR=/path/to/ext4/scratch \
  go test -short -v -count=1 -run '^TestLR596RepackThresholdRetention$'
```
The source tar recipe was verified byte-for-byte; no corpus payload is committed.
