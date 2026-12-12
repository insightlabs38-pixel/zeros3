# MA2038: aligned persistent pages behind signed archive reads
DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Same
real-history restore, normal signed ranges, ordinary packed bytes,
new disposable cache namespace. One file per object, fixed 512-page
slabs and the existing CRC32C semantics. 256 exact responses,
including fresh store/descriptor reopen; phase byte and write
counters match stock in every pair.

| Family | Stock ext4 | Aligned ext4 | Cold GET + payload |
| --- | ---: | ---: | ---: |
| curl | 442,368 B | 389,120 B (−12.0%) | 20 GET, 360,448 B |
| zstd | 258,048 B | 229,376 B (−11.1%) | 12 GET, 212,992 B |

Both served the second pass entirely locally. The curl warm signed
batch regressed in both pairs (3.58→5.78 ms and 4.63→6.37 ms).
The zstd pair times stayed comparable. This confirms the sparse
physical win on real inputs, but not a new default: investigate
a bounded metadata-sector hint before treating it as a candidate.
Configured engine cap remains logical, not a physical guarantee.
No format used outside this diagnostic run.

Replay with LR642 helper, pinned LR631 archives and LR642_EXT4.
Apply generator to pinned temporary engine, then run
`go test -short -v -run '^TestMA2038AlignedDiskPagesOnSignedArchiveRanges$'`.
