# MA2041: one bounded tag sector per open aligned-cache descriptor
DF80/DF81 stock base. Three native modes: stock stride, aligned
slab, and slab with one 4 KiB memo on that open file. New writes,
drops and descriptor close invalidate the memo. A signed hit still
checks existing CRC32C; no alternate trust path. Each mode tested
on curl and zstd twice with exact warm reopen and identical wire.

- Curl: 7 tag-sector reads replaced 22 individual tag reads per
  batch (15 memo hits). Zstd: 4 instead of 13 (9 hits).
- Physical savings stayed at 12.0% curl and 11.1% zstd.
- Timing mixed: curl memo warm batch 3.44/4.06 ms vs stock
  3.96/3.25 ms; zstd 2.79/3.32 ms vs stock 2.84/2.25 ms.

The memo removes some extra read calls, but has not established
the warm latency needed for a default. At most one sector per
open descriptor; no measured global timing or RSS gain. Test
only, and standalone cache race/fault qualification not completed.

Apply the diagnostic diff to pinned temporary zeros3.go, copy this
test and LR642 helper, use LR631 corpus/ext4, then run
`go test -short -v -run '^TestMA2041AlignedDiskPagesOnSignedArchiveRanges$'`.
