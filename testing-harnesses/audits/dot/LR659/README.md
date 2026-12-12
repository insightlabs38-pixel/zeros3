# LR659: materialized ext4 cache under equal physical budgets
Follows LR658's hypothetical block accounting with actual sparse
files, eviction at object granularity, and verification after reopening.
Access schedules repeat real LR649 archive member midpoints across
four synthetic generations, not a measured client trace.

| Constructed case | Stock hits | Aligned slab hits |
| --- | ---: | ---: |
| curl, 1 MiB | 0 / 440 | 0 / 440 |
| curl, 1.5 MiB | 0 / 440 | 352 / 440 |
| curl, 2 MiB | 352 / 440 | 352 / 440 |
| zstd, 1 MiB | 0 / 260 | 208 / 260 |
| zstd, >=1.5 MiB | 208 / 260 | 208 / 260 |

At equal hit count in 2 MiB, curl physical files were 1,835,008→
1,507,328 B; zstd 1,081,344→884,736 B. This confirms a sharp
working-set threshold in these constructed cases, not an average
cache hit-rate gain or a global physical cap. Actual ext4 extent
overhead slightly exceeds the simple model. No data left the
test, no production cache format or default changed.

Run `go run cache-cap.go EXT4_SCRATCH ../LR649/native.log`.
