# MA1861: Independent native A/B of combined DF79 carry

Compare the exact [MA1851](../MA1851/) combined patch to stock DF79
`22ab85f` with the same Go 1.27.0 toolchain, two workers, ext4 scratch,
12 MiB target and four Go-source layouts. Fresh processes, three rotated
pairs per layout. All 24 runs copied the same records within each layout,
produced exactly matching output-pack digests and sizes, and passed
all 72 signed post-reopen ranges. Plain controls transported 384
unchanged DEFLATE records, not raw fallback.

| Lane | Stock allocated | Combined allocated | Median process CPU |
|---|---:|---:|---:|
| 8 KiB raw | 15.10 MB | 9.00 MB | 37.8 → 26.3 ms |
| Mixed raw sizes | 131.61 MB | 11.39 MB | 312.7 → 288.8 ms |
| 256 KiB raw | 165.62 MB | 10.13 MB | 416.8 → 415.5 ms |
| 64 KiB plain DEFLATE | 64.16 MB | 39.49 MB | 134.9 → 121.9 ms |

Wide raw allocation fell 94% while CPU was essentially unchanged.
The mixed arm also had essentially unchanged elapsed time. These are
total allocations and fixture-specific CPU values, not process peak RSS,
a disk-I/O result, or sums of the isolated component estimates.

Use the adjacent Go test with the exact baseline and combined engines,
LR596 corpus and signed fixture helper; the launcher shows the rotated
run order and enforces identical pack digests before completing.
